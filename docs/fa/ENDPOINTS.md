# آزادی endpointها

پورت/مسیر/URL/سوکت/بروکر/لب بالانسر — همه مال شماست. دیفالت آزمایشگاه شلوغ نیست:

| چیز | دیفالت |
|-----|--------|
| پورت mock | `17913` (نه 3000/8080/18080) |
| webhook | `/pomra/webhook` |
| witness | `/pomra/state` |
| LB اختیاری | `17914` |

```bash
# فلگ · env · config — فلگ برنده است
pomra scan … --webhook-url https://you/custom --unix-socket /tmp/x.sock
docker compose -f docker-compose.lb.yml up
```

مرجع کامل: [`../ENDPOINTS.md`](../ENDPOINTS.md)
