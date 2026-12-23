-- Shared storefront policy payload for the existing customer cart response.
-- Values mirror the currently published customer website policy wording.
INSERT INTO app_settings (key, value, description)
VALUES (
    'storefront_policy',
    '{
      "dispatch_summary": "Orders are usually dispatched within 1–2 business days of confirmation.",
      "delivery_summary": "Most orders are delivered within 3–7 business days, depending on your location and serviceability.",
      "return_summary": "Most items can be returned or exchanged within 7 days of delivery.",
      "return_window_days": 7,
      "delivery_charge_summary": "Delivery charges (if any) and taxes are calculated and shown on the order summary at checkout. Any applicable charge is shown before placing the order.",
      "delivery_area_summary": "We deliver across serviceable pin codes in India."
    }'::jsonb,
    'Customer-facing shipping and return policy used by the website and mobile cart'
)
ON CONFLICT (key) DO NOTHING;
