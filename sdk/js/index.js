/** Pomra JS authoring SDK — emits pomra.assertion.v0.1 JSON for the Go CLI. */

const SCHEMA = "pomra.assertion.v0.1";

const defaultObserve = () => ({
  poll_interval_ms: 50,
  max_wait_ms: 2000,
  stable_required_reads: 2,
});

/**
 * @param {object} opts
 * @param {string} opts.scenario
 * @param {object} opts.subject
 * @param {object} opts.precondition
 * @param {object} opts.expectation
 * @param {object} [opts.stimulus]
 * @param {object} [opts.observe]
 */
export function assertion(opts) {
  const out = {
    schema: SCHEMA,
    scenario: opts.scenario,
    subject: opts.subject,
    precondition: opts.precondition,
    expectation: opts.expectation,
    stimulus: {
      repeat: 1,
      workers: 1,
      forged: false,
      ...(opts.stimulus || {}),
    },
    observe: { ...defaultObserve(), ...(opts.observe || {}) },
  };
  return JSON.parse(JSON.stringify(out));
}

export function forged(subject, { accept = false } = {}) {
  return assertion({
    scenario: "forged",
    subject,
    precondition: { payment_state: "pending", existing_credit_count: 0 },
    expectation: {
      expected_delta_credit_count: 0,
      forbid_success_status: !accept,
      require_completion: true,
    },
    stimulus: { forged: true },
  });
}

export function duplicateInitial(subject) {
  return assertion({
    scenario: "duplicate_initial",
    subject,
    precondition: { payment_state: "pending", existing_credit_count: 0 },
    expectation: {
      expected_delta_credit_count: 1,
      require_success_status: true,
      require_completion: true,
    },
    stimulus: { repeat: 5, workers: 1 },
  });
}

export function concurrent(subject) {
  return assertion({
    scenario: "concurrent",
    subject,
    precondition: { payment_state: "pending", existing_credit_count: 0 },
    expectation: {
      expected_delta_credit_count: 1,
      require_success_status: true,
      require_completion: true,
    },
    stimulus: { repeat: 2, workers: 20 },
  });
}

export { SCHEMA };
