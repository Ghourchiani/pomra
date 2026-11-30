package i18n

import "strings"

// Optional locale for CLI user-facing strings. Default English.
// Never mandatory — missing translation falls back to EN.

func Normalize(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	if strings.HasPrefix(l, "fa") || l == "persian" || l == "farsi" {
		return "fa"
	}
	return "en"
}

func DoctorAdvice(lang string) []string {
	if Normalize(lang) == "fa" {
		return []string{
			"آفلاین: pomra demo  (بدون شبکه، کافکا، دیتابیس)",
			"زنده: webhook|api|kafka + --witness-url  (docs/fa/PLATFORM.md)",
			"اختیاری: --format sarif|html ، --provider stripe|paypal|binance_pay|zarinpal ، --witness grpc",
			"پلتفرم: لینوکس / macOS / ویندوز CMD+PS / داکر / K8s — هیچ‌کدام اجباری نیست",
		}
	}
	return []string{
		"Offline: pomra demo  (no network, no broker, no DB)",
		"Live: --stimulus webhook|api|kafka + --witness-url  (docs/PLATFORM.md)",
		"Opt-in: --format sarif|html · --provider … · --witness grpc",
		"Platforms: Linux / macOS / Windows CMD+PS / Docker / K8s — none mandatory",
	}
}

func Help(lang string) string {
	if Normalize(lang) == "fa" {
		return `Pomra — CLI تست امنیت وب‌هوک پرداخت (v0.1)

هیچ زیرساختی اجباری نیست. کافکا/ردیس/دیتابیس/درگاه‌ها = اختیاری.

۱ ثانیه: CLI تست امنیت وب‌هوک پرداخت (درگاه/SaaS نیست).
۳ ثانیه: ادمین=doctor · دولوپر=demo/scan · خریدار=بدون تاثیر.

  pomra explain|doctor [--lang fa]
  pomra demo|scan …   [--log --log-file PATH --alert-webhook URL]
  pomra capabilities|providers|adapters|crypto list
  pomra sign|verify|encrypt|decrypt   # رمز/امضا اختیاری — docs/CRYPTO.md

خروجی: 0 موفق · 1 ابزار · 2 FAIL · 3 نامشخص
نقش‌ها: docs/fa/ROLES.md
`
	}
	return "" // caller uses English help
}

func Err(lang, key string) string {
	fa := map[string]string{
		"need_scenario":     "scan نیاز به --scenario یا --assertion-file دارد",
		"live_need_both":    "حالت زنده هر دو --webhook-url و --witness-url را می‌خواهد (باز هم اختیاری است)",
		"live_need_secret":  "حالت زنده به --secret نیاز دارد",
		"unknown_scenario":  "سناریوی ناشناخته",
		"unknown_command":   "دستور ناشناخته",
	}
	en := map[string]string{
		"need_scenario":    "scan requires --scenario or --assertion-file",
		"live_need_both":   "live mode requires both --webhook-url and --witness-url (still optional overall)",
		"live_need_secret": "live mode requires --secret",
		"unknown_scenario": "unknown scenario",
		"unknown_command":  "unknown command",
	}
	if Normalize(lang) == "fa" {
		if v, ok := fa[key]; ok {
			return v
		}
	}
	if v, ok := en[key]; ok {
		return v
	}
	return key
}
