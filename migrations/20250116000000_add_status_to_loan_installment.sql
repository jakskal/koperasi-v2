-- +goose Up
-- +goose StatementBegin
ALTER TABLE loan_installments
ADD COLUMN status VARCHAR(20) DEFAULT 'PENDING' NOT NULL;

-- Create enum-like check constraint
ALTER TABLE loan_installments
ADD CONSTRAINT loan_installment_status_check 
CHECK (status IN ('PENDING', 'PAID', 'OVERDUE', 'CANCELLED'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE loan_installment_changes
ADD COLUMN status VARCHAR(20) DEFAULT 'PENDING' NOT NULL;

-- Create enum-like check constraint
ALTER TABLE loan_installment_changes
ADD CONSTRAINT loan_installment_change_status_check 
CHECK (status IN ('PENDING', 'PAID', 'OVERDUE', 'CANCELLED'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE loan_installment_changes
DROP CONSTRAINT IF EXISTS loan_installment_change_status_check;

ALTER TABLE loan_installment_changes
DROP COLUMN status;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE loan_installments
DROP CONSTRAINT IF EXISTS loan_installment_status_check;

ALTER TABLE loan_installments
DROP COLUMN status;
-- +goose StatementEnd
