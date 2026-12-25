-- Products no longer need admin approval. Anything still waiting in the old
-- draft/review states becomes 'approved'; it only shows to customers once it
-- has at least 3 photos (enforced in the storefront queries).
UPDATE products
SET status       = 'approved',
    approved_at  = COALESCE(approved_at, now()),
    published_at = COALESCE(published_at, now())
WHERE status IN ('draft', 'submitted', 'under_review');
