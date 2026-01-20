-- +goose Up
-- +goose StatementBegin
ALTER TABLE loan_types
ADD COLUMN status VARCHAR(20) DEFAULT 'ACTIVE' NOT NULL;

ALTER TABLE loan_types
ADD CONSTRAINT loan_type_status_check 
CHECK (status IN ('ACTIVE', 'INACTIVE'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE saving_types
ADD COLUMN status VARCHAR(20) DEFAULT 'ACTIVE' NOT NULL;

ALTER TABLE saving_types
ADD CONSTRAINT saving_type_status_check 
CHECK (status IN ('ACTIVE', 'INACTIVE'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE saving_types
DROP CONSTRAINT IF EXISTS saving_type_status_check;

ALTER TABLE saving_types
DROP COLUMN status;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE loan_types
DROP CONSTRAINT IF EXISTS loan_type_status_check;

ALTER TABLE loan_types
DROP COLUMN status;
-- +goose StatementEnd
