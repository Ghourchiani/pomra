package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/BTF-Kabir-2020/pomra/internal/capability"
	"github.com/BTF-Kabir-2020/pomra/internal/endpoints"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/explain"
	pexport "github.com/BTF-Kabir-2020/pomra/internal/export"
	"github.com/BTF-Kabir-2020/pomra/internal/httpx"
	"github.com/BTF-Kabir-2020/pomra/internal/i18n"
	"github.com/BTF-Kabir-2020/pomra/internal/netpolicy"
	"github.com/BTF-Kabir-2020/pomra/internal/notify"
	"github.com/BTF-Kabir-2020/pomra/internal/profile"
	"github.com/BTF-Kabir-2020/pomra/internal/provider"
	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/score"
	"github.com/BTF-Kabir-2020/pomra/internal/stimulus"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

func Main(args []string) (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "pomra: fatal internal panic recovered: %v\n", r)
			code = 1
		}
	}()
	return mainInner(args)
}

func mainInner(args []string) int {
	lang := flagLang(args)
	if len(args) < 1 {
		printHelp(lang)
		return 1
	}
	switch args[0] {
	case "help", "-h", "--help":
		printHelp(lang)
		return 0
	case "version":
		fmt.Println("pomra 0.1.0")
		return 0
	case "explain":
		fmt.Println(explain.Roles(lang))
		return 0
	case "doctor":
		fmt.Println(explain.OneSecond(lang))
		fmt.Print(capability.Doctor(lang).Text())
		fmt.Println(notify.ExplainSinks())
		return 0
	case "init":
		return cmdInit(args[1:])
	case "wow":
		// Alias: demo + scoreboard + HTML hint — the viral first impression.
		args = append([]string{"--format", defaultStr(parseFlags(args[1:])["format"], "json")}, args[1:]...)
		return cmdDemo(args)
	case "capabilities":
		b, _ := json.MarshalIndent(capability.All(), "", "  ")
		fmt.Println(string(b))
		return 0
	case "providers":
		for _, p := range provider.List() {
			fmt.Printf("%-20s  %-16s  %-10s  %s\n", p.ID, p.Kind, providerStatus(p.ID), p.DisplayName)
		}
		return 0
	case "adapters":
		for _, a := range witness.Catalog() {
			fmt.Printf("%-18s  %-8s  %-16s  optional=%v  %s\n", a.Name, a.Status, a.Kind, a.Optional, a.Description)
		}
		return 0
	case "sign":
		return cmdSign(args[1:])
	case "verify":
		return cmdVerify(args[1:])
	case "crypto":
		return cmdCrypto(args[1:])
	case "encrypt":
		return cmdEncrypt(args[1:])
	case "decrypt":
		return cmdDecrypt(args[1:])
	case "policy":
		return cmdPolicy(args[1:])
	case "history":
		return cmdHistory(args[1:])
	case "report":
		return cmdReport(args[1:])
	case "diff":
		return cmdDiff(args[1:])
	case "scan":
		return cmdScan(args[1:], lang)
	case "demo":
		return cmdDemo(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "%s %q\n", i18n.Err(lang, "unknown_command"), args[0])
		printHelp(lang)
		return 1
	}
}

func flagLang(args []string) string {
	f := parseFlags(args)
	if v := f["lang"]; v != "" {
		return i18n.Normalize(v)
	}
	return "en"
}

func providerStatus(id string) string {
	switch id {
	case "generic":
		return "complete"
	case "stripe", "standard_webhooks", "paypal", "binance_pay", "zarinpal", "idpay", "nextpay":
		return "optional"
	default:
		return "planned"
	}
}

func printHelp(lang string) {
	if h := i18n.Help(lang); h != "" {
		fmt.Print(h)
		return
	}
	fmt.Print(`Pomra — online payment security test tool (v0.1)
Moves no money · not a gateway · catches fake/replay/double-credit tricks before launch.
`)
	fmt.Println(explain.OneSecond(lang))
	fmt.Print(`
Nothing mandatory. Kafka/Redis/SQL/PSP/log/alert = opt-in.

  pomra explain|doctor [--lang fa]
  pomra init [--dir .] [--force]    # drop assertions + GitHub Action
  pomra wow | demo | scan …         # wow = demo with scoreboard
  pomra capabilities|providers|adapters|crypto list
  pomra policy list|allow|deny|ignore|unlock|check …
  pomra history [--limit N] | history clear
  pomra report summarize --file report.json [--format text|md|json]
  pomra diff --a baseline.json --b current.json
  pomra sign|verify [--provider … | --alg hmac-sha256|hmac-sha512|ed25519|rsa-sha256 …]
  pomra encrypt|decrypt --alg aes-256-gcm|none --key … --body …

Optional: --format · --config · --lock lab|prod · --suite-file · --log · live URLs
  --url-scheme · --allow-host/--deny-host/--ignore-host · --policy-file
  --tls-insecure · --tls-ca · --history-file · --allow-private
  --targets-file · --targets-parallel · --unix-socket
Crypto/policy/history/fleet/LB/suites are opt-in (docs/CRYPTO.md · NETWORK.md · ENDPOINTS.md · ORG.md).
Exit: 0 PASS · 1 config · 2 FAIL · 3 INCONCLUSIVE
`)
}

func emit(rep report.Report, format string, bus *notify.Bus) (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "pomra: emit panic recovered: %v\n", r)
			code = 1
		}
	}()
	if bus != nil {
		for _, r := range rep.Results {
			bus.Verdict(r.Assertion.Scenario, string(r.Overall.Code), r.Overall.ExitCode, r.Evidence.RunID)
		}
		bus.Verdict("_overall", string(rep.Overall.Code), rep.Overall.ExitCode, "")
	}
	sc := score.FromReport(rep)
	color := os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	fmt.Fprint(os.Stderr, score.Board(sc, color))
	b, err := pexport.Render(rep, format)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(string(b))
	fmt.Fprintln(os.Stderr, rep.Overall.Message)
	return rep.Overall.ExitCode
}

func busFromFlags(f map[string]string) *notify.Bus {
	cfg := notify.ParseConfigMap(f)
	if !cfg.Enabled {
		return nil
	}
	return notify.New(cfg)
}

func cmdDemo(args []string) int {
	f := parseFlags(args)
	bus := busFromFlags(f)
	if bus != nil {
		defer bus.Close()
		bus.Info("demo_start", nil)
	}
	led := witness.NewLedger()
	sub := evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_demo", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
	results := []scenario.Result{
		scenario.RunInstrumented(scenario.Forged(sub, false), led),
	}
	led2 := witness.NewLedger()
	results = append(results, scenario.RunInstrumented(scenario.ReplayAfterSuccess(evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_replay", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}), led2))
	led3 := witness.NewLedger()
	results = append(results, scenario.RunInstrumented(scenario.DuplicateInitial(evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_dup", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}, false), led3))
	led4 := witness.NewLedger()
	results = append(results, scenario.RunInstrumented(scenario.Concurrent(evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_conc", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}, false), led4))
	led5 := witness.NewLedger()
	results = append(results, scenario.RunInstrumented(scenario.AmountTamper(evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_amt", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}, false), led5))
	led6 := witness.NewLedger()
	results = append(results, scenario.RunInstrumented(scenario.DuplicateInitial(evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_bug", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}, true), led6))
	led7 := witness.NewLedger()
	zp := evidence.Subject{Provider: "zarinpal", MerchantRef: "m1", PaymentRef: "pay_zp_bug", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
	results = append(results, scenario.RunVerifyAPIInstrumented(scenario.VerifyAPISkipVerify(zp), led7, false, false))
	led8 := witness.NewLedger()
	zp2 := evidence.Subject{Provider: "zarinpal", MerchantRef: "m1", PaymentRef: "pay_zp_ok", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
	results = append(results, scenario.RunVerifyAPIInstrumented(scenario.VerifyAPIRequireVerify(zp2), led8, true, true))
	rep := report.Build(results)
	code := emit(rep, f["format"], bus)
	recordHistory(f, "demo", "suite", string(rep.Overall.Code), code, "", "", "")
	return code
}

func cmdScan(args []string, lang string) int {
	f := parseFlags(args)
	applyEnvOverrides(f)
	if err := profile.ApplyLock(f, f["lock"]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	prof, err := profile.LoadFile(f["config"])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	prof = profile.MergeFlags(prof, f)
	if prof.Format != "" && f["format"] == "" {
		f["format"] = prof.Format
	}
	if prof.AssertFile != "" && f["assertion-file"] == "" {
		f["assertion-file"] = prof.AssertFile
	}
	if prof.Scenario != "" && f["scenario"] == "" {
		f["scenario"] = prof.Scenario
	}
	if prof.Provider != "" && f["provider"] == "" {
		f["provider"] = prof.Provider
	}
	if prof.WebhookURL != "" && f["webhook-url"] == "" {
		f["webhook-url"] = prof.WebhookURL
	}
	if prof.WitnessURL != "" && f["witness-url"] == "" {
		f["witness-url"] = prof.WitnessURL
	}
	if prof.Secret != "" && f["secret"] == "" {
		f["secret"] = prof.Secret
	}
	if prof.StimulusKind != "" && f["stimulus"] == "" {
		f["stimulus"] = prof.StimulusKind
	}
	if prof.APIURL != "" && f["api-url"] == "" {
		f["api-url"] = prof.APIURL
	}
	if prof.APIMethod != "" && f["api-method"] == "" {
		f["api-method"] = prof.APIMethod
	}
	if prof.KafkaPublishURL != "" && f["kafka-publish-url"] == "" {
		f["kafka-publish-url"] = prof.KafkaPublishURL
	}
	if prof.KafkaTopic != "" && f["kafka-topic"] == "" {
		f["kafka-topic"] = prof.KafkaTopic
	}
	if prof.WitnessKind != "" && f["witness"] == "" {
		f["witness"] = prof.WitnessKind
	}
	if prof.UnixSocket != "" && f["unix-socket"] == "" {
		f["unix-socket"] = prof.UnixSocket
	}
	if err := prof.ValidateLive(); err != nil && prof.Mode == "live" {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// merge optional notify block from config into flags if present
	if prof.Notify != nil {
		if v, ok := prof.Notify["enabled"].(bool); ok && v {
			f["log"] = "true"
		}
		if v, ok := prof.Notify["file_path"].(string); ok && v != "" {
			f["log-file"] = v
		}
		if v, ok := prof.Notify["webhook_url"].(string); ok && v != "" {
			f["alert-webhook"] = v
		}
		if v, ok := prof.Notify["min_level"].(string); ok && v != "" {
			f["log-level"] = v
		}
	}
	bus := busFromFlags(f)
	if bus != nil {
		defer bus.Close()
		bus.Info("scan_start", map[string]any{"scenario": f["scenario"]})
	}

	if path := f["suite-file"]; path != "" && path != "true" {
		return cmdScanSuite(path, f, bus)
	}

	var a scenario.Assertion
	if path := f["assertion-file"]; path != "" {
		a, err = scenario.LoadAssertionFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "assertion-file: %v\n", err)
			return 1
		}
	} else {
		sc := f["scenario"]
		if sc == "" {
			fmt.Fprintln(os.Stderr, i18n.Err(lang, "need_scenario"))
			return 1
		}
		sub := evidence.Subject{
			Provider:                      defaultStr(f["provider"], "generic"),
			MerchantRef:                   defaultStr(f["merchant-ref"], "merchant_1"),
			PaymentRef:                    defaultStr(f["payment-ref"], "pay_1"),
			ExpectedAuthoritativeAmount:   10000,
			ExpectedAuthoritativeCurrency: "IRR",
		}
		if v := f["amount"]; v != "" {
			n, e := strconv.ParseInt(v, 10, 64)
			if e != nil {
				fmt.Fprintf(os.Stderr, "bad --amount: %v\n", e)
				return 1
			}
			sub.ExpectedAuthoritativeAmount = n
		}
		switch sc {
		case "forged", "owasp_missing_sig":
			a = scenario.Forged(sub, f["behavior"] == "accept_forged")
		case "replay_after_success", "owasp_replay":
			a = scenario.ReplayAfterSuccess(sub)
		case "duplicate_initial":
			a = scenario.DuplicateInitial(sub, f["behavior"] == "buggy_duplicate")
		case "concurrent", "owasp_idempotency":
			a = scenario.Concurrent(sub, f["behavior"] == "buggy_duplicate")
		case "amount_tamper", "owasp_amount":
			a = scenario.AmountTamper(sub, f["behavior"] == "amount_loose")
		case "verify_api_skip":
			a = scenario.VerifyAPISkipVerify(sub)
		case "verify_api_ok":
			a = scenario.VerifyAPIRequireVerify(sub)
		default:
			fmt.Fprintf(os.Stderr, "%s %q\n", i18n.Err(lang, "unknown_scenario"), sc)
			return 1
		}
		if f["behavior"] != "" {
			a.Behavior = f["behavior"]
		}
		a.Normalize()
		if err := a.Validate(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}

	// verify_api scenarios use dedicated instrumentation path (no live HTTP required)
	if a.Scenario == "verify_api_skip" || a.Scenario == "verify_api_ok" {
		led := witness.NewLedger()
		doVerify := a.Scenario == "verify_api_ok"
		res := scenario.RunVerifyAPIInstrumented(a, led, doVerify, true)
		rep := report.Build([]scenario.Result{res})
		code := emit(rep, f["format"], bus)
		recordHistory(f, "scan", a.Scenario, string(rep.Overall.Code), code, "", "", "")
		return code
	}

	// Multi-domain / multi-IP / hybrid fleet (optional)
	if f["targets-file"] != "" {
		return cmdScanFleet(a, f, bus)
	}

	webhookURL := f["webhook-url"]
	witnessURL := f["witness-url"]
	apiURL := f["api-url"]
	kafkaPub := f["kafka-publish-url"]
	stimKind := defaultStr(f["stimulus"], "webhook")
	liveRequested := witnessURL != "" || webhookURL != "" || apiURL != "" || kafkaPub != ""
	if liveRequested {
		if witnessURL == "" {
			fmt.Fprintln(os.Stderr, i18n.Err(lang, "live_need_both"))
			return 1
		}
		np, err := buildLivePolicy(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		pol := np.URLPolicy()
		if d, err := checkTargetURL(witnessURL, np); err != nil {
			fmt.Fprintf(os.Stderr, "witness-url: %v\n", err)
			if d == netpolicy.Ignore {
				recordHistory(f, "scan", a.Scenario, "INCONCLUSIVE", 3, webhookURL, witnessURL, "ignored")
				return 3
			}
			return 1
		}
		httpClient, err := httpx.New(httpx.Options{
			Insecure:   np.TLSInsecure,
			CAFile:     np.TLSCAFile,
			UnixSocket: unixSocketFlag(f),
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var firer stimulus.Firer
		secret := f["secret"]
		switch stimKind {
		case "webhook", "":
			if webhookURL == "" {
				fmt.Fprintln(os.Stderr, i18n.Err(lang, "live_need_both"))
				return 1
			}
			if secret == "" {
				fmt.Fprintln(os.Stderr, i18n.Err(lang, "live_need_secret"))
				return 1
			}
			if err := validate.Secret(secret, f["allow-weak-secret"] == "true"); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if d, err := checkTargetURL(webhookURL, np); err != nil {
				fmt.Fprintf(os.Stderr, "webhook-url: %v\n", err)
				if d == netpolicy.Ignore {
					recordHistory(f, "scan", a.Scenario, "INCONCLUSIVE", 3, webhookURL, witnessURL, "ignored")
					return 3
				}
				return 1
			}
			firer = &stimulus.WebhookHTTP{URL: webhookURL, Secret: secret, Client: httpClient}
		case "api":
			target := apiURL
			if target == "" {
				target = webhookURL
			}
			if target == "" {
				fmt.Fprintln(os.Stderr, "api stimulus needs --api-url")
				return 1
			}
			if d, err := checkTargetURL(target, np); err != nil {
				fmt.Fprintf(os.Stderr, "api-url: %v\n", err)
				if d == netpolicy.Ignore {
					recordHistory(f, "scan", a.Scenario, "INCONCLUSIVE", 3, target, witnessURL, "ignored")
					return 3
				}
				return 1
			}
			firer = &stimulus.APIHTTP{URL: target, Method: defaultStr(f["api-method"], "POST"), Client: httpClient}
		case "kafka":
			if kafkaPub == "" {
				fmt.Fprintln(os.Stderr, "kafka stimulus needs --kafka-publish-url")
				return 1
			}
			if d, err := checkTargetURL(kafkaPub, np); err != nil {
				fmt.Fprintf(os.Stderr, "kafka-publish-url: %v\n", err)
				if d == netpolicy.Ignore {
					recordHistory(f, "scan", a.Scenario, "INCONCLUSIVE", 3, kafkaPub, witnessURL, "ignored")
					return 3
				}
				return 1
			}
			firer = &stimulus.KafkaPublish{
				PublishURL: kafkaPub,
				Topic:      defaultStr(f["kafka-topic"], "pomra.stimulus"),
				KeyHeader:  defaultStr(f["payment-ref"], a.Subject.PaymentRef),
				Client:     httpClient,
			}
		default:
			fmt.Fprintf(os.Stderr, "unknown --stimulus %q (webhook|api|kafka)\n", stimKind)
			return 1
		}
		if err := a.Validate(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var adap witness.Adapter
		switch defaultStr(f["witness"], "http_json") {
		case "http_json", "":
			adap = witness.HTTPJSONBridge{Inner: &witness.HTTPJSON{BaseURL: witnessURL, URLPolicy: pol, Client: httpClient}}
		case "grpc":
			adap = witness.GRPCBridge{Inner: &witness.GRPCJSON{Endpoint: witnessURL, Client: httpClient}}
		default:
			fmt.Fprintf(os.Stderr, "unknown --witness %q (http_json|grpc)\n", f["witness"])
			return 1
		}
		res, err := scenario.RunLive(a, scenario.LiveOptions{
			WebhookURL: webhookURL, WebhookSecret: secret, Witness: adap, Stimulus: firer,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "live scan: %v\n", err)
			recordHistory(f, "scan", a.Scenario, "ERROR", 1, webhookURL, witnessURL, err.Error())
			return 1
		}
		rep := report.Build([]scenario.Result{res})
		code := emit(rep, f["format"], bus)
		recordHistory(f, "scan", a.Scenario, string(rep.Overall.Code), code, webhookURL, witnessURL, "")
		return code
	}

	led := witness.NewLedger()
	res := scenario.RunInstrumented(a, led)
	rep := report.Build([]scenario.Result{res})
	code := emit(rep, f["format"], bus)
	recordHistory(f, "scan", a.Scenario, string(rep.Overall.Code), code, "", "", "instrumented")
	return code
}

func cmdSign(args []string) int {
	f := parseFlags(args)
	if f["alg"] != "" {
		sig, code := signWithAlg(f)
		if code != 0 {
			return code
		}
		fmt.Println(sig)
		return 0
	}
	prov, secret, body := f["provider"], f["secret"], f["body"]
	if prov == "" || secret == "" || body == "" {
		fmt.Fprintln(os.Stderr, "sign requires --provider --secret --body  (or --alg …)")
		return 1
	}
	ts := provider.NowUnix()
	if v := f["ts"]; v != "" {
		var n int64
		if _, err := fmt.Sscan(v, &n); err != nil {
			return 1
		}
		ts = n
	}
	if err := validate.BodySize(len(body)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := validate.Secret(secret, f["allow-weak-secret"] == "true"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	switch prov {
	case "generic":
		fmt.Println(provider.SignGeneric(secret, body, ts))
	case "stripe":
		fmt.Println(provider.SignStripe(secret, body, ts))
	case "standard_webhooks":
		id := defaultStr(f["id"], "msg_1")
		if err := validate.Ref("id", id); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(provider.SignStandardWebhooks(secret, id, body, ts))
	case "binance_pay":
		nonce := defaultStr(f["nonce"], "nonce32charsnonce32charsnonce12")
		fmt.Println(provider.SignBinancePayHMAC(secret, fmt.Sprintf("%d", ts), nonce, body))
	case "paypal":
		fmt.Fprintln(os.Stderr, "paypal: CRC message string (RSA cert verify is integrator-supplied, optional)")
		fmt.Println(provider.PayPalSignedMessage(defaultStr(f["id"], "tid"), defaultStr(f["ts-str"], fmt.Sprintf("%d", ts)), defaultStr(f["webhook-id"], "WHK"), []byte(body)))
	default:
		fmt.Fprintf(os.Stderr, "sign: provider %q not enabled for signing in CLI\n", prov)
		return 1
	}
	return 0
}

func cmdVerify(args []string) int {
	f := parseFlags(args)
	if f["alg"] != "" {
		return verifyWithAlg(f)
	}
	prov, secret, body, sig := f["provider"], f["secret"], f["body"], f["sig"]
	if prov == "" || secret == "" || body == "" || sig == "" {
		fmt.Fprintln(os.Stderr, "verify requires --provider --secret --body --sig  (or --alg …)")
		return 1
	}
	if err := validate.BodySize(len(body)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := validate.Secret(secret, f["allow-weak-secret"] == "true"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := validate.HexSignature(sig); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	now := provider.NowUnix()
	ts := now
	if v := f["ts"]; v != "" {
		_, _ = fmt.Sscan(v, &ts)
	}
	var ok bool
	var reason string
	switch prov {
	case "generic":
		ok, reason = provider.VerifyGeneric(secret, body, sig, ts, now, 300)
	case "stripe":
		ok, reason = provider.VerifyStripe(secret, body, sig, now, 300)
	case "standard_webhooks":
		ok, reason = provider.VerifyStandardWebhooks(secret, defaultStr(f["id"], "msg_1"), body, sig, ts, now, 300)
	case "binance_pay":
		nonce := defaultStr(f["nonce"], "nonce32charsnonce32charsnonce12")
		ok, reason = provider.VerifyBinancePayHMAC(secret, fmt.Sprintf("%d", ts), nonce, body, sig)
	default:
		fmt.Fprintf(os.Stderr, "verify: provider %q not enabled in CLI verify path\n", prov)
		return 1
	}
	if !ok {
		fmt.Printf("INVALID %s\n", reason)
		return 2
	}
	fmt.Println("VALID")
	return 0
}

func parseFlags(args []string) map[string]string {
	out := map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 3 || a[:2] != "--" {
			continue
		}
		key := a[2:]
		if i+1 < len(args) && (len(args[i+1]) < 2 || args[i+1][:2] != "--") {
			out[key] = args[i+1]
			i++
		} else {
			out[key] = "true"
		}
	}
	return out
}

// applyEnvOverrides fills empty flags from POMRA_* env (flags always win).
func applyEnvOverrides(f map[string]string) {
	set := func(flag, env string) {
		if f[flag] != "" {
			return
		}
		if v := os.Getenv(env); v != "" {
			f[flag] = v
		}
	}
	set("webhook-url", endpoints.EnvWebhookURL)
	set("witness-url", endpoints.EnvWitnessURL)
	set("api-url", endpoints.EnvAPIURL)
	set("kafka-publish-url", endpoints.EnvKafkaPublishURL)
	set("kafka-topic", endpoints.EnvKafkaTopic)
	set("secret", endpoints.EnvSecret)
	set("unix-socket", endpoints.EnvUnixSocket)
	set("policy-file", endpoints.EnvPolicyFile)
	set("history-file", endpoints.EnvHistoryFile)
	if f["allow-private"] == "" && os.Getenv(endpoints.EnvAllowPrivate) != "" {
		f["allow-private"] = os.Getenv(endpoints.EnvAllowPrivate)
	}
}

func defaultStr(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func unixSocketFlag(f map[string]string) string {
	v := f["unix-socket"]
	if v == "" || v == "true" {
		return ""
	}
	return v
}

