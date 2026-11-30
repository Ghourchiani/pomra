# Pomra

**Pomra** یک CLI محلی کوچک برای **تست امنیت وب‌هوک پرداخت** است.

پول جابه‌جا نمی‌کند. بانک / درگاه / فروشگاه نیست.  
قبل از لانچ چک می‌کند سیستم‌تان با پیام تقلبی، تکرار، race، دستکاری مبلغ و حقه‌های مشابه گول نخورد.

[![CI](https://github.com/BTF-Kabir-2020/pomra/actions/workflows/ci.yml/badge.svg)](https://github.com/BTF-Kabir-2020/pomra/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/BTF-Kabir-2020/pomra?style=flat-square&label=release)](https://github.com/BTF-Kabir-2020/pomra/releases/latest)
[![License](https://img.shields.io/github/license/BTF-Kabir-2020/pomra?style=flat-square)](LICENSE)

<p align="center">
  <img src="docs/media/social/before-after.jpg" alt="Pomra — HTTP 200 در برابر Evidence→Verdict" width="640" />
</p>

**English:** [`README.md`](README.md)

---

## نصب

- **باینری:** [Releases · v0.1.0](https://github.com/BTF-Kabir-2020/pomra/releases/tag/v0.1.0) (لینوکس / مک / ویندوز + `SHA256SUMS.txt`)
- **داکر:** `docker pull ghcr.io/btf-kabir-2020/pomra:0.1.0` (GitHub Packages / GHCR)
- **از سورس:** پایین

مستندات داخل همین ریپو هستند — Wiki خانهٔ دوم docs نیست.

## شروع سریع

```bash
make test && make build
./bin/pomra explain --lang fa
./bin/pomra wow                 # اسکوربرد؛ خروج ۲ عمدی است (FAIL تعمدی)
./bin/pomra demo --format html > score.html
```

ویندوز:

```powershell
powershell -File scripts/build.ps1
.\bin\pomra.exe wow
```

هیچ infra اجباری نیست. کافکا، ردیس، دیتابیس و درگاه زنده همه اختیاری‌اند.

---

## نتیجه تست

| نتیجه | معنی |
|--------|------|
| **PASS** (خروج `0`) | این سناریو زیر assertionها اوکی بود |
| **FAIL** (خروج `2`) | سوراخ پیدا شد |
| **INCONCLUSIVE** (خروج `3`) | شواهد ناقص — **امن حساب نکن** |
| خطای پیکربندی (خروج `1`) | فلگ / ستاپ اشتباه |

اسکور HTML: `./bin/pomra demo --format html > score.html`

---

## بعدش چی؟

| می‌خوای | برو اینجا |
|---------|-----------|
| آموزش گام‌به‌گام | [`docs/fa/TUTORIAL.md`](docs/fa/TUTORIAL.md) |
| نصب روی همه پلتفرم‌ها + Docker | [`docs/GETTING_STARTED.md`](docs/GETTING_STARTED.md) |
| مرجع دستورات | [`docs/fa/CLI.md`](docs/fa/CLI.md) |
| سازمان / CI / suite / قفل lab·prod | [`docs/ORG.md`](docs/ORG.md) |
| پوشش صادقانهٔ درگاه‌ها | [`docs/fa/SUPPORT.md`](docs/fa/SUPPORT.md) |
| فهرست کامل | [`docs/INDEX.md`](docs/INDEX.md) |
| ارتباط | [`docs/fa/CONTACT.md`](docs/fa/CONTACT.md) |

---

## نگهدارنده

نویسندهٔ متن‌باز (نه محصول شرکتی): [پویا قورچیانی](https://ghourchiani.ir) · [گیت‌هاب](https://github.com/BTF-Kabir-2020) · [ایمیل](mailto:pouya@pouyagh.ir)

لحن: [`docs/BRAND_VOICE.md`](docs/BRAND_VOICE.md) · وضعیت: [`docs/STATUS.md`](docs/STATUS.md)
