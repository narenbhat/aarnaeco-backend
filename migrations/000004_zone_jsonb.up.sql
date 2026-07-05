ALTER TABLE zone_configs ALTER COLUMN cities TYPE jsonb USING cities::jsonb;
ALTER TABLE zone_configs ALTER COLUMN pin_codes TYPE jsonb USING pin_codes::jsonb;
ALTER TABLE zone_configs ALTER COLUMN boundary_coords TYPE jsonb USING boundary_coords::jsonb;
CREATE INDEX IF NOT EXISTS idx_zone_pin_codes_gin ON zone_configs USING GIN (pin_codes);
CREATE INDEX IF NOT EXISTS idx_zone_cities_gin ON zone_configs USING GIN (cities);
