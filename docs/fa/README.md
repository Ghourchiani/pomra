# Pomra — راهنمای فارسی

## در چند ثانیه

**Pomra چیست؟**  
یه برنامهٔ کوچک برای **تست امنیت پرداخت آنلاین**.  
پول جابه‌جا نمی‌کند. درگاه پرداخت / بانک / فروشگاه نیست.

**فایده‌اش؟**  
قبل از لانچ چک می‌کند سیستم مغازه/سایت با حقه‌های رایج گول نخورد: پیام تقلبی، تکرار الکی، چندبار واریز به کیف پول، دستکاری مبلغ و مشابه.

**به درد کی می‌خورد؟**  
تیم فنی و کسانی که می‌خواهند قبل از انتشار ریسک کمتری داشته باشند. خریدار فروشگاه چیزی حس نمی‌کند — ابزار پشت‌صحنه است.

**نتیجه تست:** سبز (اوکی این سناریو) · قرمز (سوراخ) · خاکستری (نمیشه مطمئن شد ≠ سالم).

معرفی سازمان‌ها: [`ORG.md`](ORG.md) · انگلیسی: [`../../README.md`](../../README.md)

> **۱ ثانیه (فنی):** CLI تست امنیت وب‌هوک پرداخت.  
> **۳ ثانیه:** اسکوربرد + `wow` / `init` / `scan` · هیچ infra اجباری نیست.

**فهرست مستندات:** [`../INDEX.md`](../INDEX.md)  
**آموزش:** [`TUTORIAL.md`](TUTORIAL.md) · **CLI:** [`CLI.md`](CLI.md) · **ارتباط:** [`CONTACT.md`](CONTACT.md)

نگهدارنده (نویسندهٔ متن‌باز، نه محصول شرکتی): [پویا قورچیانی](https://ghourchiani.ir) · [گیت‌هاب](https://github.com/BTF-Kabir-2020) · [یوتیوب](https://www.youtube.com/@Tekoya-learn) · [تلگرام](https://t.me/Tekoya_Learn) · [ایمیل](mailto:pouya@pouyagh.ir) · لحن: [`../BRAND_VOICE.md`](../BRAND_VOICE.md)

```bash
make build
./bin/pomra explain --lang fa
./bin/pomra wow
./bin/pomra demo --format html > score.html
./bin/pomra init
```

## نقش‌ها و درگاه‌ها
- [`ROLES.md`](ROLES.md) — ادمین / دولوپر / خریدار  
- [`SUPPORT.md`](SUPPORT.md) — زرین‌پال تا بایننس (صادقانه)  
- [`MEDIA_KIT.md`](MEDIA_KIT.md) — لوگو، استیل سوشال، ویدیو دمو، متن لانچ  
- [`../UPLOAD_GUIDE.md`](../UPLOAD_GUIDE.md) — راهنمای آپلود و ریلیز روی GitHub  
- [`PLATFORM.md`](PLATFORM.md) — لینوکس / macOS / ویندوز / داکر / K8s  
- [`CRYPTO.md`](CRYPTO.md) — امضا/رمز اختیاری (`none` معتبر است)  
- [`API_DOCS.md`](API_DOCS.md) — OpenAPI · Postman · `make rest-test`  
- [`API.md`](API.md) — قرارداد وب‌هوک و شاهد  
- [`SECURITY.md`](SECURITY.md) — اعتبارسنجی و SSRF/SQL  
- [`GLOSSARY.md`](GLOSSARY.md) — واژه‌نامه  
```bash
make rest-test && make sim
```

## اصل
**هیچ چیز اجباری نیست.** کافکا/ردیس/DB/درگاه = اختیاری.

## زنده (اختیاری)
```bash
make mock-sut          # پیش‌فرض :17913 و مسیر /pomra/*
make live-demo
```

## کد خروج
`0` موفق · `1` خطا · `2` FAIL · `3` نامشخص (شواهد ناقص ≠ امن)

وضعیت: [`../STATUS.md`](../STATUS.md)
