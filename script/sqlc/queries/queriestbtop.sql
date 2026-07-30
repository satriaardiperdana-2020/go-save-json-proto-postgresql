-- name: CreateTransactionOrderProduct :one
INSERT INTO tb_transaction_order_product (tbtop_note)
VALUES ($1)
    RETURNING tbtop_id, tbtop_note;

-- name: GetTransactionOrderProduct :one
SELECT tbtop_id, tbtop_note
FROM tb_transaction_order_product
WHERE tbtop_id = $1;