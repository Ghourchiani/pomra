# نیاز سازمان‌ها (خلاصه)

```bash
pomra report summarize --file report.json --format text   # کارت Compliance
pomra diff --a baseline.json --b current.json             # رگرسیون (خروج ۲ = بدتر شده)
pomra scan --suite-file examples/suites/ci-core.suite.json
pomra scan --lock lab …    # لوکال/داکر
pomra scan --lock prod …   # فقط https؛ بدون tls-insecure / weak / private
```

CI: `examples/ci/` · فیچر کامل: [`../ORG.md`](../ORG.md)
