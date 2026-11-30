<?php
/**
 * Plugin Name: Pomra Witness (Example)
 * Description: Read-only REST state for Pomra http_json adapter. Staging/test only.
 * Version: 0.1.1
 *
 * Install as MU-plugin or normal plugin on a TEST site. Do not expose on production
 * without auth. Pomra Core does not require WordPress — this is optional DX.
 */

add_action('rest_api_init', function () {
    register_rest_route('pomra/v1', '/state', [
        'methods'  => 'GET',
        'permission_callback' => function () {
            // Tighten for real deploys (application password / capability).
            return current_user_can('manage_woocommerce') || current_user_can('manage_options') || (defined('POMRA_WITNESS_OPEN') && POMRA_WITNESS_OPEN);
        },
        'callback' => function (WP_REST_Request $req) {
            $provider     = sanitize_text_field((string) $req->get_param('provider'));
            $merchant_ref = sanitize_text_field((string) $req->get_param('merchant_ref'));
            $payment_ref  = sanitize_text_field((string) $req->get_param('payment_ref'));
            if (!$provider || !$merchant_ref || !$payment_ref) {
                return new WP_REST_Response(['error' => 'missing identity'], 400);
            }

            $status   = 'pending';
            $credits  = [];
            $complete = false;

            // WooCommerce path: map payment_ref → order meta / transaction id.
            if (function_exists('wc_get_orders')) {
                $orders = wc_get_orders([
                    'limit'      => 1,
                    'return'     => 'objects',
                    'meta_key'   => '_transaction_id',
                    'meta_value' => $payment_ref,
                ]);
                if (!$orders) {
                    // Fallback: order id encoded as payment_ref (e.g. order_123).
                    if (preg_match('/^(?:order_)?(\d+)$/', $payment_ref, $m)) {
                        $order = wc_get_order((int) $m[1]);
                        if ($order) {
                            $orders = [$order];
                        }
                    }
                }
                if ($orders) {
                    $order = $orders[0];
                    $complete = true;
                    $amount = (int) round(((float) $order->get_total()) * 100); // minor units guess
                    $currency = $order->get_currency() ?: 'IRR';
                    if (in_array($order->get_status(), ['processing', 'completed'], true)) {
                        $status = 'credited';
                        $credits[] = [
                            'credit_id' => 'woo_' . $order->get_id(),
                            'amount'    => $amount,
                            'currency'  => $currency,
                        ];
                    } elseif (in_array($order->get_status(), ['failed', 'cancelled', 'refunded'], true)) {
                        $status = 'failed';
                    } else {
                        $status = 'pending';
                        $complete = false;
                    }
                }
            }

            return [
                'payment_status'      => $status,
                'credits'             => $credits,
                'processing_complete' => $complete,
            ];
        },
    ]);
});
