CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Roles Table
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_roles_deleted_at ON roles(deleted_at);

-- Permissions Table
CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_permissions_deleted_at ON permissions(deleted_at);

-- Users Table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    is_verified BOOLEAN DEFAULT FALSE NOT NULL,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    login_attempts INT DEFAULT 0 NOT NULL,
    locked_until TIMESTAMP WITH TIME ZONE,
    verification_token VARCHAR(255),
    reset_password_token VARCHAR(255),
    reset_password_expiry TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- User Roles Junction Table
CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

-- Role Permissions Junction Table
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID REFERENCES permissions(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

-- Refresh Tokens Table
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    token VARCHAR(512) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    revoked BOOLEAN DEFAULT FALSE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token ON refresh_tokens(token);

-- Audit Logs Table
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    endpoint VARCHAR(255) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    user_agent VARCHAR(255) NOT NULL,
    details JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

-- Seed Data: Roles
INSERT INTO roles (id, name, description) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'SUPER_ADMIN', 'Super Administrator with full platform control'),
('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'ADMIN', 'Administrator with user management and reporting rights'),
('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', 'USER', 'Standard user with own profile access'),
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'DONOR', 'Households, restaurants, hotels generating used cooking oil'),
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'COLLECTOR', 'Field agents responsible for collecting used oil'),
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'WAREHOUSE_ADMIN', 'Manages warehouse operations and stock reconciliation'),
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'RECYCLER', 'Biodiesel and recycling companies purchasing lots'),
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'ZONE_MANAGER', 'Manages city, district, or regional operations')
ON CONFLICT (name) DO NOTHING;

-- Seed Data: Permissions
INSERT INTO permissions (id, name, description) VALUES
-- Admin Permissions
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a21', 'CREATE_USER', 'Ability to create new users'),
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'READ_USER', 'Ability to read user details'),
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', 'UPDATE_USER', 'Ability to update user details'),
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a24', 'DELETE_USER', 'Ability to delete users'),
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a25', 'MANAGE_ROLES', 'Ability to manage roles'),
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a26', 'MANAGE_PERMISSIONS', 'Ability to manage permissions'),
('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a27', 'VIEW_AUDIT_LOGS', 'Ability to view system audit logs'),
-- Shared / KYC
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01', 'REGISTER_ACCOUNT', 'Register account'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02', 'COMPLETE_KYC', 'Complete KYC verification'),
-- Donor Permissions
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a03', 'CREATE_PICKUP_REQUEST', 'Create pickup requests'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a04', 'VIEW_PICKUP_STATUS', 'View pickup status'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a05', 'CONFIRM_COLLECTED_VOLUME', 'Confirm collected volume'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a06', 'VIEW_COLLECTION_HISTORY', 'View collection history'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a07', 'VIEW_PAYOUT_HISTORY', 'View payout history'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a08', 'DOWNLOAD_ESG_REPORTS', 'Download ESG reports'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a09', 'DOWNLOAD_CARBON_OFFSETS', 'Download carbon offset certificates'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a10', 'RAISE_DISPUTES', 'Raise disputes'),
-- Collector Permissions
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'ACCEPT_COLLECTION_TASK', 'Accept collection tasks'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'REJECT_COLLECTION_TASK', 'Reject collection tasks'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', 'UPDATE_PICKUP_STATUS', 'Update pickup status'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'RECORD_COLLECTED_QUANTITY', 'Record collected quantity'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'UPLOAD_COLLECTION_PHOTO', 'Upload collection photos'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'GRADE_OIL_QUALITY', 'Grade oil quality'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'GENERATE_COLLECTION_RECEIPT', 'Generate collection receipt'),
-- Warehouse Admin Permissions
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'MANAGE_WAREHOUSE_INVENTORY', 'Manage warehouse inventory'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a19', 'RECORD_INBOUND_SHIPMENT', 'Record inbound shipments'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a20', 'RECORD_OUTBOUND_SHIPMENT', 'Record outbound shipments'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a21', 'CREATE_INVENTORY_LOT', 'Create inventory lots'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'QUALITY_VERIFICATION', 'Quality verification'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', 'BATCH_MANAGEMENT', 'Batch management'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a24', 'STOCK_RECONCILIATION', 'Stock reconciliation'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a25', 'GENERATE_INVENTORY_REPORT', 'Generate inventory reports'),
-- Recycler Permissions
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a26', 'REGISTER_COMPANY_ACCOUNT', 'Register company account'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a27', 'BROWSE_UCO_LOTS', 'Browse available UCO lots'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a28', 'PLACE_BIDS', 'Place bids on lots'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a29', 'PURCHASE_LOTS', 'Purchase lots'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a30', 'DOWNLOAD_COMPLIANCE_DOCUMENTS', 'Download compliance documents'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31', 'VIEW_TRANSACTION_HISTORY', 'View transaction history'),
-- Zone Manager Permissions
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a32', 'MONITOR_ZONE_PERFORMANCE', 'Monitor city/zone performance'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 'APPROVE_COLLECTOR', 'Approve collectors'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34', 'ASSIGN_TERRITORY', 'Assign collection territories'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35', 'VIEW_OPERATIONAL_KPIS', 'View operational KPIs'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a36', 'RESOLVE_DISPUTES', 'Resolve disputes'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a37', 'MODERATE_USERS', 'Moderate users'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a38', 'SUSPEND_COLLECTOR', 'Suspend collectors'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a39', 'VIEW_ZONE_ANALYTICS', 'View zone analytics'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a40', 'GENERATE_REGIONAL_REPORT', 'Generate regional reports'),
-- Super Admin / Global configuration permissions
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41', 'CONFIGURE_PRICING_ENGINE', 'Configure global pricing engine'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42', 'FINANCIAL_RECONCILIATION', 'Financial reconciliation'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43', 'TRACK_REVENUE', 'Revenue tracking'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44', 'MANAGE_MARKETPLACE', 'Marketplace management'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a45', 'AI_FORECASTING', 'AI forecasting engine'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a46', 'MANAGE_NOTIFICATIONS', 'Notification management'),
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a47', 'MANAGE_GLOBAL_SETTINGS', 'Global settings')
ON CONFLICT (name) DO NOTHING;

-- Seed Data: Role Permissions
-- SUPER_ADMIN permissions (All permissions)
INSERT INTO role_permissions (role_id, permission_id)
SELECT 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', id FROM permissions
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- ADMIN permissions (Standard Admin permissions)
INSERT INTO role_permissions (role_id, permission_id) VALUES
('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'd0eebc99-9c0b-4ef8-bb6d-6bb9bd380a21'),
('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'd0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22'),
('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'd0eebc99-9c0b-4ef8-bb6d-6bb9bd380a23')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- DONOR permissions
INSERT INTO role_permissions (role_id, permission_id) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01'), -- REGISTER_ACCOUNT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02'), -- COMPLETE_KYC
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a03'), -- CREATE_PICKUP_REQUEST
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a04'), -- VIEW_PICKUP_STATUS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a05'), -- CONFIRM_COLLECTED_VOLUME
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a06'), -- VIEW_COLLECTION_HISTORY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a07'), -- VIEW_PAYOUT_HISTORY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a08'), -- DOWNLOAD_ESG_REPORTS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a09'), -- DOWNLOAD_CARBON_OFFSETS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a10')  -- RAISE_DISPUTES
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- COLLECTOR permissions
INSERT INTO role_permissions (role_id, permission_id) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01'), -- REGISTER_ACCOUNT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02'), -- COMPLETE_KYC
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a04'), -- VIEW_PICKUP_STATUS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'), -- ACCEPT_COLLECTION_TASK
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12'), -- REJECT_COLLECTION_TASK
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13'), -- UPDATE_PICKUP_STATUS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14'), -- RECORD_COLLECTED_QUANTITY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15'), -- UPLOAD_COLLECTION_PHOTO
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16'), -- GRADE_OIL_QUALITY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17'), -- GENERATE_COLLECTION_RECEIPT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a07'), -- VIEW_PAYOUT_HISTORY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a10')  -- RAISE_DISPUTES
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- WAREHOUSE_ADMIN permissions
INSERT INTO role_permissions (role_id, permission_id) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18'), -- MANAGE_WAREHOUSE_INVENTORY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a19'), -- RECORD_INBOUND_SHIPMENT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a20'), -- RECORD_OUTBOUND_SHIPMENT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a21'), -- CREATE_INVENTORY_LOT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22'), -- QUALITY_VERIFICATION
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a23'), -- BATCH_MANAGEMENT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a24'), -- STOCK_RECONCILIATION
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a25')  -- GENERATE_INVENTORY_REPORT
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- RECYCLER permissions
INSERT INTO role_permissions (role_id, permission_id) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a26'), -- REGISTER_COMPANY_ACCOUNT
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02'), -- COMPLETE_KYC
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a27'), -- BROWSE_UCO_LOTS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a28'), -- PLACE_BIDS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a29'), -- PURCHASE_LOTS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a30'), -- DOWNLOAD_COMPLIANCE_DOCUMENTS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31')  -- VIEW_TRANSACTION_HISTORY
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- ZONE_MANAGER permissions
INSERT INTO role_permissions (role_id, permission_id) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a32'), -- MONITOR_ZONE_PERFORMANCE
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33'), -- APPROVE_COLLECTOR
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34'), -- ASSIGN_TERRITORY
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35'), -- VIEW_OPERATIONAL_KPIS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a36'), -- RESOLVE_DISPUTES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a37'), -- MODERATE_USERS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a38'), -- SUSPEND_COLLECTOR
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a39'), -- VIEW_ZONE_ANALYTICS
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a40')  -- GENERATE_REGIONAL_REPORT
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Default User: superadmin@b2b-backend.com (Password: SuperPassword@2026 hashed with bcrypt)
INSERT INTO users (id, email, password_hash, first_name, last_name, is_verified, is_active) VALUES
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31', 'superadmin@b2b-backend.com', '$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW', 'Super', 'Admin', TRUE, TRUE)
ON CONFLICT (email) DO NOTHING;

-- Assign SUPER_ADMIN role to default superadmin user
INSERT INTO user_roles (user_id, role_id) VALUES
('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11')
ON CONFLICT (user_id, role_id) DO NOTHING;
