DROP INDEX IF EXISTS idx_zone_pin_codes_gin;
DROP INDEX IF EXISTS idx_zone_cities_gin;
ALTER TABLE zone_configs ALTER COLUMN cities TYPE text USING cities::text;
ALTER TABLE zone_configs ALTER COLUMN pin_codes TYPE text USING pin_codes::text;
ALTER TABLE zone_configs ALTER COLUMN boundary_coords TYPE text USING boundary_coords::text;
