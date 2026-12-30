ALTER TABLE doctors ADD COLUMN image text NOT NULL CHECK (image <> '');
ALTER TABLE markets ADD COLUMN image text NOT NULL CHECK (image <> '');
CREATE UNIQUE INDEX doctors_doctor_name_unique ON doctors (doctor_name);
CREATE UNIQUE INDEX markets_market_name_unique ON markets (market_name);
ALTER TABLE markets ADD CONSTRAINT markets_type_market_check
  CHECK (type_market IN ('supermarket', 'convenience store', 'grocery store'));
