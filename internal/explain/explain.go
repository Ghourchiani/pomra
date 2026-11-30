package explain

import (
	"fmt"
	"strings"

	"github.com/BTF-Kabir-2020/pomra/internal/i18n"
)

// Instant comprehension copy — second 1 / seconds 3.

func OneSecond(lang string) string {
	if i18n.Normalize(lang) == "fa" {
		return "Pomra = تست امنیت پرداخت آنلاین (پول جابه‌جا نمی‌کند · درگاه نیست · می‌گوید سیستم با پیام تقلبی/دوباره‌زدن گول می‌خورد یا نه)."
	}
	return "Pomra = online payment security test tool (moves no money · not a gateway · checks if fake/replay/double-credit tricks fool your system)."
}

func ThreeSeconds(lang string) string {
	if i18n.Normalize(lang) == "fa" {
		return strings.TrimSpace(`
ثانیه ۱: ابزار تست امنیت پرداخت — نه بانک، نه درگاه، نه صندوق فروش.
ثانیه ۳:
  • ساده: قبل از لانچ ببین سوراخ داری یا نه (سبز / قرمز / نامشخص)
  • ادمین: pomra doctor — چه چیزهایی خاموش/روشن‌اند
  • دولوپر: pomra demo | scan | wow — بدون زیرساخت اجباری
  • خریدار فروشگاه: هیچ تغییری حس نمی‌کند (فقط CI/استیجینگ)
  • لاگ/آلارم/درگاه‌ها/کافکا: همه اختیاری
`)
	}
	return strings.TrimSpace(`
Second 1: payment security test tool — not a bank, gateway, or checkout app.
Second 3:
  • Plain: catch holes before launch (pass / fail / inconclusive)
  • Admin:  pomra doctor — see what is on/off
  • Dev:    pomra demo | scan | wow — zero mandatory infra
  • Shopper: unaffected (CI/staging only, not checkout)
  • Logs/alerts/gateways/Kafka: all optional
`)
}

func Roles(lang string) string {
	if i18n.Normalize(lang) == "fa" {
		return fmt.Sprintf("%s\n\n%s\n\nنقش‌ها → docs/fa/ROLES.md", OneSecond(lang), ThreeSeconds(lang))
	}
	return fmt.Sprintf("%s\n\n%s\n\nRoles → docs/ROLES.md", OneSecond(lang), ThreeSeconds(lang))
}
