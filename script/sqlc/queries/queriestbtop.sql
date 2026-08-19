-- name: CreateTransactionOrderProduct :one
INSERT INTO tb_transaction_order_product (tbtop_quantity, tbtop_note)
VALUES ($1, $2)
    RETURNING tbtop_id, tbtop_quantity, tbtop_note;

-- name: GetTransactionOrderProduct :one
SELECT tbtop_id, tbtop_quantity, tbtop_note
FROM tb_transaction_order_product
WHERE tbtop_id = $1;


-- name: GetProductSummary :many
SELECT
    tbtop_id,
    tbtop_quantity,
    tbtop_note -> 'summary' as summary
FROM
    tb_transaction_order_product
WHERE tbtop_id = $1;