# @pomra/authoring (JS)

Author `pomra.assertion.v0.1` JSON for the Go CLI. Same model as the Python SDK.

```js
import { forged, duplicateInitial } from "@pomra/authoring";
import { writeFileSync } from "node:fs";

const subject = {
  provider: "generic",
  merchant_ref: "m1",
  payment_ref: "pay_1",
  expected_authoritative_amount: 10000,
  expected_authoritative_currency: "IRR",
};

writeFileSync("forged.json", JSON.stringify(forged(subject), null, 2));
```

```bash
pomra scan --assertion-file forged.json \
  --webhook-url http://localhost:3000/webhook \
  --witness-url http://localhost:3000/pomra/state \
  --secret SECRET
```

WordPress/Node: expose a read-only witness JSON endpoint (see `examples/`).
