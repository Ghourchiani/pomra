# پشتیبانی پلتفرم — لینوکس · macOS · ویندوز · داکر · کوبرنتیز

هسته Pomra یک **باینری Go** است. بروکر/دیتابیس/K8s اجباری نیست.

| سطح | روش |
|-----|-----|
| **macOS** (Intel + Apple Silicon) | Native: `make build` / `bash scripts/build.sh` → `./bin/pomra`. ریلیز: `darwin-amd64` و `darwin-arm64`. |
| **لینوکس / WSL** | `make build` → `./bin/pomra` |
| **ویندوز PowerShell** | `powershell -File scripts/build.ps1` → `.\bin\pomra.exe` |
| **ویندوز CMD** | `scripts\build.bat` → `bin\pomra.exe` |
| **داکر** | `docker build -t pomra:local .` |
| **کوبرنتیز** | `deploy/kubernetes/` (اختیاری) |
| **کراس** | `make cross` |

## ویندوز: PowerShell در برابر CMD

| شِل | بیلد | اجرا |
|-----|------|------|
| **CMD** | `scripts\build.bat` | `bin\pomra.exe wow` |
| **PowerShell** | `powershell -File scripts\build.ps1` | `.\bin\pomra.exe wow` |

مسیر لینوکسی `./bin/pomra` را در CMD پیست نکنید.

جزئیات کامل: [`../PLATFORM.md`](../PLATFORM.md)
