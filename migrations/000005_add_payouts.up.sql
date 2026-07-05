CREATE TABLE IF NOT EXISTS payout_transactions (
    id uuid DEFAULT uuid_generate_v4() PRIMARY KEY,
    donor_id uuid NOT NULL REFERENCES users(id),
    pickup_request_id uuid REFERENCES pickup_requests(id),
    amount numeric(10,2) NOT NULL,
    payment_gateway varchar(50) NOT NULL,
    transaction_reference varchar(255) UNIQUE NOT NULL,
    status varchar(50) NOT NULL DEFAULT 'PENDING',
    completed_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamp with time zone
);

CREATE INDEX IF NOT EXISTS idx_payout_transactions_deleted_at ON payout_transactions(deleted_at);
