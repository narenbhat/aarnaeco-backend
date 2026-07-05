CREATE TABLE IF NOT EXISTS warehouses (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name varchar(100) NOT NULL,
    address text,
    city varchar(100),
    state varchar(100),
    pincode varchar(20),
    latitude numeric(10,8),
    longitude numeric(11,8),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamp with time zone
);

CREATE INDEX idx_warehouses_deleted_at ON warehouses(deleted_at);

ALTER TABLE tanks ADD COLUMN IF NOT EXISTS warehouse_id uuid;
-- if there is already warehouse_id, it is fine since IF NOT EXISTS.
