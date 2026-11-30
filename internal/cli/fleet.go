package cli

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/BTF-Kabir-2020/pomra/internal/httpx"
	"github.com/BTF-Kabir-2020/pomra/internal/netpolicy"
	"github.com/BTF-Kabir-2020/pomra/internal/notify"
	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/stimulus"
	"github.com/BTF-Kabir-2020/pomra/internal/targets"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

// cmdScanFleet runs one scenario against many domains/IPs/hybrids.
// One bad host → INCONCLUSIVE for that target only; others continue.
func cmdScanFleet(a scenario.Assertion, f map[string]string, bus *notify.Bus) int {
	list, err := targets.Load(f["targets-file"])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if id := f["target-id"]; id != "" && id != "true" {
		list, err = targets.FilterID(list, id)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	if v := f["target-index"]; v != "" && v != "true" {
		idx, e := strconv.Atoi(v)
		if e != nil {
			fmt.Fprintf(os.Stderr, "bad --target-index: %v\n", e)
			return 1
		}
		list, err = targets.PickIndex(list, idx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	par := 1
	if v := f["targets-parallel"]; v != "" && v != "true" {
		if n, e := strconv.Atoi(v); e == nil {
			par = n
		}
	} else if f["targets-parallel"] == "true" {
		par = 10
	}
	par = targets.ClampParallel(par, len(list))
	fmt.Fprintf(os.Stderr, "pomra: fleet targets=%d parallel=%d\n", len(list), par)

	results := make([]scenario.Result, len(list))
	sem := make(chan struct{}, par)
	var wg sync.WaitGroup
	for i, t := range list {
		wg.Add(1)
		go func(i int, t targets.Target) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					results[i] = tagTarget(scenario.InconclusiveOf(a, "engine", fmt.Sprintf("fleet panic on %s: %v", t.ID, r)), t.ID)
				}
			}()
			results[i] = runTargetLive(a, f, t)
		}(i, t)
	}
	wg.Wait()

	rep := report.Build(results)
	code := emit(rep, f["format"], bus)
	recordHistory(f, "scan-fleet", a.Scenario, string(rep.Overall.Code), code, "", "", fmt.Sprintf("n=%d", len(list)))
	return code
}

func tagTarget(res scenario.Result, id string) scenario.Result {
	// INFO does not vote in verdict.Combine — label only
	res.Verdicts = append([]verdict.Item{{
		ID: "target", Code: verdict.Code("INFO"), Message: id,
	}}, res.Verdicts...)
	res.Overall = verdict.Combine(res.Verdicts)
	return res
}

func runTargetLive(base scenario.Assertion, f map[string]string, t targets.Target) scenario.Result {
	a := base
	a.Subject.PaymentRef = base.Subject.PaymentRef + "_" + t.ID
	if a.Subject.PaymentRef == "_"+t.ID {
		a.Subject.PaymentRef = "pay_" + t.ID
	}
	a.Normalize()

	ff := map[string]string{}
	for k, v := range f {
		ff[k] = v
	}
	ff["webhook-url"] = t.WebhookURL
	ff["witness-url"] = t.WitnessURL
	ff["api-url"] = t.APIURL
	ff["kafka-publish-url"] = t.KafkaURL
	ff["stimulus"] = t.Stimulus
	if t.Secret != "" {
		ff["secret"] = t.Secret
	}
	if t.AllowPrivate {
		ff["allow-private"] = "true"
	}

	np, err := buildLivePolicy(ff)
	if err != nil {
		return tagTarget(scenario.InconclusiveOf(a, "policy", err.Error()), t.ID)
	}
	pol := np.URLPolicy()

	check := func(label, raw string) (scenario.Result, bool) {
		if raw == "" {
			return scenario.Result{}, true
		}
		d, err := checkTargetURL(raw, np)
		if err != nil {
			// deny/ignore/SSRF → isolate as INCONCLUSIVE; never abort fleet
			msg := fmt.Sprintf("%s: %v", label, err)
			id := "target"
			if d == netpolicy.Ignore {
				id = "ignore"
			} else if d == netpolicy.Deny {
				id = "deny"
			}
			return tagTarget(scenario.InconclusiveOf(a, id, msg), t.ID), false
		}
		return scenario.Result{}, true
	}
	if res, ok := check("witness-url", t.WitnessURL); !ok {
		return res
	}

	httpClient, err := httpx.New(httpx.Options{
		Insecure:   np.TLSInsecure,
		CAFile:     np.TLSCAFile,
		UnixSocket: unixSocketFlag(ff),
	})
	if err != nil {
		return tagTarget(scenario.InconclusiveOf(a, "tls", err.Error()), t.ID)
	}

	var firer stimulus.Firer
	secret := ff["secret"]
	switch t.Stimulus {
	case "webhook", "":
		if res, ok := check("webhook-url", t.WebhookURL); !ok {
			return res
		}
		if err := validate.Secret(secret, ff["allow-weak-secret"] == "true"); err != nil {
			return tagTarget(scenario.InconclusiveOf(a, "secret", err.Error()), t.ID)
		}
		firer = &stimulus.WebhookHTTP{URL: t.WebhookURL, Secret: secret, Client: httpClient}
	case "api":
		u := t.APIURL
		if u == "" {
			u = t.WebhookURL
		}
		if res, ok := check("api-url", u); !ok {
			return res
		}
		firer = &stimulus.APIHTTP{URL: u, Method: defaultStr(ff["api-method"], "POST"), Client: httpClient}
	case "kafka":
		if res, ok := check("kafka-publish-url", t.KafkaURL); !ok {
			return res
		}
		firer = &stimulus.KafkaPublish{
			PublishURL: t.KafkaURL,
			Topic:      defaultStr(ff["kafka-topic"], "pomra.stimulus"),
			KeyHeader:  a.Subject.PaymentRef,
			Client:     httpClient,
		}
	default:
		return tagTarget(scenario.InconclusiveOf(a, "stimulus", "unknown stimulus "+t.Stimulus), t.ID)
	}

	var adap witness.Adapter
	switch defaultStr(ff["witness"], "http_json") {
	case "http_json", "":
		adap = witness.HTTPJSONBridge{Inner: &witness.HTTPJSON{BaseURL: t.WitnessURL, URLPolicy: pol, Client: httpClient}}
	case "grpc":
		adap = witness.GRPCBridge{Inner: &witness.GRPCJSON{Endpoint: t.WitnessURL, Client: httpClient}}
	default:
		return tagTarget(scenario.InconclusiveOf(a, "witness", "unknown witness kind"), t.ID)
	}

	res, err := scenario.RunLive(a, scenario.LiveOptions{
		WebhookURL: t.WebhookURL, WebhookSecret: secret, Witness: adap, Stimulus: firer,
	})
	if err != nil {
		return tagTarget(scenario.InconclusiveOf(a, "live", err.Error()), t.ID)
	}
	return tagTarget(res, t.ID)
}
