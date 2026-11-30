-- +goose Up

ALTER TABLE market_orders RENAME TO orders;
ALTER TABLE orders RENAME CONSTRAINT market_orders_pkey TO orders_pkey;
ALTER TABLE orders RENAME CONSTRAINT market_orders_owner_id_fkey TO orders_owner_id_fkey;
ALTER TABLE orders RENAME CONSTRAINT market_orders_amount_check TO orders_amount_check;
ALTER TABLE orders RENAME CONSTRAINT market_orders_status_check TO orders_status_check;

ALTER TABLE market_services RENAME TO service_listings;
ALTER TABLE service_listings RENAME CONSTRAINT market_services_pkey TO service_listings_pkey;
ALTER TABLE service_listings RENAME CONSTRAINT market_services_owner_id_fkey TO service_listings_owner_id_fkey;
ALTER TABLE service_listings RENAME CONSTRAINT market_services_amount_check TO service_listings_amount_check;
ALTER TABLE service_listings RENAME CONSTRAINT market_services_status_check TO service_listings_status_check;

ALTER TABLE market_offers RENAME TO offers;
ALTER TABLE offers RENAME CONSTRAINT market_offers_pkey TO offers_pkey;
ALTER TABLE offers RENAME CONSTRAINT market_offers_order_id_fkey TO offers_order_id_fkey;
ALTER TABLE offers RENAME CONSTRAINT market_offers_freelancer_id_fkey TO offers_freelancer_id_fkey;
ALTER TABLE offers RENAME CONSTRAINT market_offers_amount_check TO offers_amount_check;
ALTER TABLE offers RENAME CONSTRAINT market_offers_status_check TO offers_status_check;
ALTER TABLE offers RENAME CONSTRAINT market_offers_order_id_freelancer_id_key TO offers_order_id_freelancer_id_key;

ALTER TABLE market_deals RENAME TO deals;
ALTER TABLE deals RENAME CONSTRAINT market_deals_pkey TO deals_pkey;
ALTER TABLE deals RENAME CONSTRAINT market_deals_customer_id_fkey TO deals_customer_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT market_deals_freelancer_id_fkey TO deals_freelancer_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT market_deals_order_id_key TO deals_order_id_key;
ALTER TABLE deals RENAME CONSTRAINT market_deals_order_id_fkey TO deals_order_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT market_deals_service_id_fkey TO deals_service_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT market_deals_amount_check TO deals_amount_check;
ALTER TABLE deals RENAME CONSTRAINT market_deals_status_check TO deals_status_check;
ALTER TABLE deals RENAME CONSTRAINT market_deals_check TO deals_check;
ALTER TABLE deals RENAME CONSTRAINT market_deals_check1 TO deals_check1;
ALTER INDEX market_deals_customer_idx RENAME TO deals_customer_idx;
ALTER INDEX market_deals_freelancer_idx RENAME TO deals_freelancer_idx;
ALTER INDEX market_deals_active_service_idx RENAME TO deals_active_service_idx;

ALTER TABLE market_reviews RENAME TO reviews;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_pkey TO reviews_pkey;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_deal_id_fkey TO reviews_deal_id_fkey;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_reviewer_id_fkey TO reviews_reviewer_id_fkey;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_recipient_id_fkey TO reviews_recipient_id_fkey;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_recipient_role_check TO reviews_recipient_role_check;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_rating_check TO reviews_rating_check;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_check TO reviews_check;
ALTER TABLE reviews RENAME CONSTRAINT market_reviews_deal_id_reviewer_id_key TO reviews_deal_id_reviewer_id_key;
ALTER INDEX market_reviews_reviewer_idx RENAME TO reviews_reviewer_idx;
ALTER INDEX market_reviews_recipient_idx RENAME TO reviews_recipient_idx;

-- +goose Down

ALTER TABLE orders RENAME CONSTRAINT orders_pkey TO market_orders_pkey;
ALTER TABLE orders RENAME CONSTRAINT orders_owner_id_fkey TO market_orders_owner_id_fkey;
ALTER TABLE orders RENAME CONSTRAINT orders_amount_check TO market_orders_amount_check;
ALTER TABLE orders RENAME CONSTRAINT orders_status_check TO market_orders_status_check;
ALTER TABLE orders RENAME TO market_orders;

ALTER TABLE service_listings RENAME CONSTRAINT service_listings_pkey TO market_services_pkey;
ALTER TABLE service_listings RENAME CONSTRAINT service_listings_owner_id_fkey TO market_services_owner_id_fkey;
ALTER TABLE service_listings RENAME CONSTRAINT service_listings_amount_check TO market_services_amount_check;
ALTER TABLE service_listings RENAME CONSTRAINT service_listings_status_check TO market_services_status_check;
ALTER TABLE service_listings RENAME TO market_services;

ALTER TABLE offers RENAME CONSTRAINT offers_pkey TO market_offers_pkey;
ALTER TABLE offers RENAME CONSTRAINT offers_order_id_fkey TO market_offers_order_id_fkey;
ALTER TABLE offers RENAME CONSTRAINT offers_freelancer_id_fkey TO market_offers_freelancer_id_fkey;
ALTER TABLE offers RENAME CONSTRAINT offers_amount_check TO market_offers_amount_check;
ALTER TABLE offers RENAME CONSTRAINT offers_status_check TO market_offers_status_check;
ALTER TABLE offers RENAME CONSTRAINT offers_order_id_freelancer_id_key TO market_offers_order_id_freelancer_id_key;
ALTER TABLE offers RENAME TO market_offers;

ALTER TABLE deals RENAME CONSTRAINT deals_pkey TO market_deals_pkey;
ALTER TABLE deals RENAME CONSTRAINT deals_customer_id_fkey TO market_deals_customer_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT deals_freelancer_id_fkey TO market_deals_freelancer_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT deals_order_id_key TO market_deals_order_id_key;
ALTER TABLE deals RENAME CONSTRAINT deals_order_id_fkey TO market_deals_order_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT deals_service_id_fkey TO market_deals_service_id_fkey;
ALTER TABLE deals RENAME CONSTRAINT deals_amount_check TO market_deals_amount_check;
ALTER TABLE deals RENAME CONSTRAINT deals_status_check TO market_deals_status_check;
ALTER TABLE deals RENAME CONSTRAINT deals_check TO market_deals_check;
ALTER TABLE deals RENAME CONSTRAINT deals_check1 TO market_deals_check1;
ALTER INDEX deals_customer_idx RENAME TO market_deals_customer_idx;
ALTER INDEX deals_freelancer_idx RENAME TO market_deals_freelancer_idx;
ALTER INDEX deals_active_service_idx RENAME TO market_deals_active_service_idx;
ALTER TABLE deals RENAME TO market_deals;

ALTER TABLE reviews RENAME CONSTRAINT reviews_pkey TO market_reviews_pkey;
ALTER TABLE reviews RENAME CONSTRAINT reviews_deal_id_fkey TO market_reviews_deal_id_fkey;
ALTER TABLE reviews RENAME CONSTRAINT reviews_reviewer_id_fkey TO market_reviews_reviewer_id_fkey;
ALTER TABLE reviews RENAME CONSTRAINT reviews_recipient_id_fkey TO market_reviews_recipient_id_fkey;
ALTER TABLE reviews RENAME CONSTRAINT reviews_recipient_role_check TO market_reviews_recipient_role_check;
ALTER TABLE reviews RENAME CONSTRAINT reviews_rating_check TO market_reviews_rating_check;
ALTER TABLE reviews RENAME CONSTRAINT reviews_check TO market_reviews_check;
ALTER TABLE reviews RENAME CONSTRAINT reviews_deal_id_reviewer_id_key TO market_reviews_deal_id_reviewer_id_key;
ALTER INDEX reviews_reviewer_idx RENAME TO market_reviews_reviewer_idx;
ALTER INDEX reviews_recipient_idx RENAME TO market_reviews_recipient_idx;
ALTER TABLE reviews RENAME TO market_reviews;
