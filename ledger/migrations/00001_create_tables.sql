-- +goose Up

create table if not exists budgets(
	id serial primary key,
	category text unique not null, 
	limit_amount numeric(14, 2) not null check(limit_amount > 0),
	period text
);

create table if not exists expenses(
	id serial primary key, 
	amount numeric(14,2) not null check(amount > 0),
	category text not null, 
	description text, 
	date date not null
);

-- +goose Down
drop table if exists expenses;
drop table if exists budgets;