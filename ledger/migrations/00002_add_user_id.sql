-- +goose Up
ALTER TABLE budgets ADD COLUMN user_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE expenses ADD COLUMN user_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE budgets DROP CONSTRAINT budgets_category_key;
ALTER TABLE budgets ADD CONSTRAINT budgets_user_category_key UNIQUE (user_id, category);

CREATE INDEX expenses_user_category_date_idx ON expenses (user_id, category, date);

-- +goose Down
DROP INDEX IF EXISTS expenses_user_category_date_idx;

ALTER TABLE budgets DROP CONSTRAINT budgets_user_category_key;
DELETE FROM budgets a USING budgets b WHERE a.category = b.category AND a.id > b.id;
ALTER TABLE budgets ADD CONSTRAINT budgets_category_key UNIQUE (category);

ALTER TABLE expenses DROP COLUMN user_id;
ALTER TABLE budgets DROP COLUMN user_id;
