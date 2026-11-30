package explain

import (
	"fmt"
	"strings"

	"github.com/BTF-Kabir-2020/pomra/internal/i18n"
)

// Instant comprehension copy — second 1 / seconds 3.

func OneSecond(lang string) string {
	if i18n.Normalize(lang) == "fa" {
		return "Pomra = CLI تست امنیت وب‌هوک پرداخت (درگاه نیست · SaaS نیست · کافکا اجباری نیست)."
	}
	return "Pomra = Payment webhook security testing CLI (not a gateway · not SaaS · nothing mandatory)."
}

func ThreeSeconds(lang string) string {
	if i18n.Normalize(lang) == "fa" {
		return strings.TrimSpace(`
ثانیه ۱: ابزار تست امنیت callback/webhook پرداخت.
ثانیه ۳:
  • ادمین: pomra doctor — ببین چه چیزهایی خاموش/روشن‌اند
  • دولوپر: pomra demo | scan — بدون زیرساخت
  • کاربر فروشگاه: هیچ تغییری حس نمی‌کند (فقط CI/استیجینگ)
  • لاگ/آلارم/SARIF/درگاه‌ها: همه اختیاری و قابل کاستومایز
`)
	}
	return strings.TrimSpace(`
Second 1: security testing CLI for payment webhooks/callbacks.
Second 3:
  • Admin:  pomra doctor — see what is on/off
  • Dev:    pomra demo | scan — zero infra required
  • Shopper: unaffected (runs in CI/staging, not checkout)
  • Logs/alerts/SARIF/gateways: all optional & customizable
`)
}

func Roles(lang string) string {
	if i18n.Normalize(lang) == "fa" {
		return fmt.Sprintf("%s\n\n%s\n\nنقش‌ها → docs/fa/ROLES.md", OneSecond(lang), ThreeSeconds(lang))
	}
	return fmt.Sprintf("%s\n\n%s\n\nRoles → docs/ROLES.md", OneSecond(lang), ThreeSeconds(lang))
}
