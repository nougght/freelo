-- +goose Up

CREATE TABLE market_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users (id),
    title VARCHAR(120) NOT NULL,
    description VARCHAR(4000) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'assigned', 'completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE market_services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users (id),
    title VARCHAR(120) NOT NULL,
    description VARCHAR(4000) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE market_offers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES market_orders (id),
    freelancer_id UUID NOT NULL REFERENCES users (id),
    message VARCHAR(2000) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (order_id, freelancer_id)
);

CREATE TABLE market_deals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL REFERENCES users (id),
    freelancer_id UUID NOT NULL REFERENCES users (id),
    order_id UUID UNIQUE REFERENCES market_orders (id),
    service_id UUID REFERENCES market_services (id),
    title VARCHAR(120) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'funded', 'delivered', 'released')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (customer_id <> freelancer_id),
    CHECK ((order_id IS NULL) <> (service_id IS NULL))
);

CREATE INDEX market_deals_customer_idx ON market_deals (customer_id);
CREATE INDEX market_deals_freelancer_idx ON market_deals (freelancer_id);
CREATE UNIQUE INDEX market_deals_active_service_idx
    ON market_deals (customer_id, service_id)
    WHERE service_id IS NOT NULL AND status <> 'released';

CREATE TABLE market_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deal_id UUID NOT NULL REFERENCES market_deals (id),
    reviewer_id UUID NOT NULL REFERENCES users (id),
    recipient_id UUID NOT NULL REFERENCES users (id),
    recipient_role TEXT NOT NULL CHECK (recipient_role IN ('customer', 'freelancer')),
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment VARCHAR(2000) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (reviewer_id <> recipient_id),
    UNIQUE (deal_id, reviewer_id)
);

CREATE INDEX market_reviews_reviewer_idx ON market_reviews (reviewer_id);
CREATE INDEX market_reviews_recipient_idx ON market_reviews (recipient_id);

-- +goose Down

DROP TABLE market_reviews;
DROP TABLE market_deals;
DROP TABLE market_offers;
DROP TABLE market_services;
DROP TABLE market_orders;
