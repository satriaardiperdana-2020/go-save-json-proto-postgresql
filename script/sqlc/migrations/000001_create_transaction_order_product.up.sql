CREATE TABLE public.tb_transaction_order_product (
    tbtop_id bigserial NOT NULL,
    tbtop_note jsonb NOT NULL,
    CONSTRAINT tb_transaction_order_product_pk PRIMARY KEY (tbtop_id)
);