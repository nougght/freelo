-- +goose Up

CREATE TABLE wallets (
    user_id UUID PRIMARY KEY REFERENCES users (id),
    available BIGINT NOT NULL CHECK (available >= 0),
    reserved BIGINT NOT NULL CHECK (reserved >= 0)
);

CREATE TABLE escrow_holds (
    deal_id UUID PRIMARY KEY REFERENCES deals (id),
    customer_id UUID NOT NULL REFERENCES users (id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    state TEXT NOT NULL CHECK (state IN ('held', 'paid', 'refunded'))
);

CREATE TABLE wallet_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id),
    request_id UUID,
    deal_id UUID REFERENCES deals (id),
    kind TEXT NOT NULL CHECK (kind IN ('top_up', 'hold', 'release', 'income', 'refund')),
    amount BIGINT NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, request_id),
    UNIQUE (deal_id, kind)
);

CREATE INDEX wallet_entries_user_idx ON wallet_entries (user_id, created_at DESC, id DESC);

-- previously reserved deals used simulated funds
INSERT INTO escrow_holds (deal_id, customer_id, amount, state)
SELECT id, customer_id, amount, 'held' FROM deals WHERE status IN ('funded', 'delivered');

INSERT INTO wallets (user_id, available, reserved)
SELECT customer_id, 0, sum(amount)::bigint FROM escrow_holds GROUP BY customer_id;

INSERT INTO wallet_entries (user_id, deal_id, kind, amount)
SELECT customer_id, deal_id, 'hold', amount FROM escrow_holds;

ALTER TABLE deals DROP CONSTRAINT deals_status_check;
ALTER TABLE deals ADD CONSTRAINT deals_status_check CHECK (status IN ('pending', 'funded', 'delivered', 'released', 'refunded'));
ALTER TABLE orders DROP CONSTRAINT orders_status_check;
ALTER TABLE orders ADD CONSTRAINT orders_status_check CHECK (status IN ('open', 'assigned', 'completed', 'cancelled'));
DROP INDEX deals_active_service_idx;
CREATE UNIQUE INDEX deals_active_service_idx ON deals (customer_id, service_id)
    WHERE service_id IS NOT NULL AND status NOT IN ('released', 'refunded');

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id),
    actor_id UUID NOT NULL REFERENCES users (id),
    kind TEXT NOT NULL CHECK (kind IN ('new_offer', 'offer_accepted', 'service_purchased', 'deal_funded', 'deal_delivered', 'deal_released', 'deal_refunded')),
    subject TEXT NOT NULL,
    target_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at TIMESTAMPTZ
);

CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC, id DESC);
CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;

-- +goose Down

DROP TABLE notifications;
DROP TABLE wallet_entries;
DROP TABLE escrow_holds;
DROP TABLE wallets;

ALTER TABLE deals DROP CONSTRAINT deals_status_check;
ALTER TABLE deals ADD CONSTRAINT deals_status_check CHECK (status IN ('pending', 'funded', 'delivered', 'released'));
ALTER TABLE orders DROP CONSTRAINT orders_status_check;
ALTER TABLE orders ADD CONSTRAINT orders_status_check CHECK (status IN ('open', 'assigned', 'completed'));
DROP INDEX deals_active_service_idx;
CREATE UNIQUE INDEX deals_active_service_idx ON deals (customer_id, service_id)
    WHERE service_id IS NOT NULL AND status <> 'released';
