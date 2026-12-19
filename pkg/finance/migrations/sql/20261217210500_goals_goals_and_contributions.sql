-- Module: goals. A goal has a target, an amount already saved before the app, optional linked
-- transactions (any Pix, boleto or purchase) and optional installment plans (installment plan goal_id).
-- Keeping the money apart is optional per goal and off by default (separate_money, account_id).

-- +goose Up
CREATE TABLE finance_goal (
    goal_id           BIGINT       NOT NULL PRIMARY KEY,
    uid               BIGINT       NOT NULL,
    deleted           BOOLEAN      NOT NULL DEFAULT FALSE,
    name              VARCHAR(255) NOT NULL,
    icon              BIGINT       NOT NULL DEFAULT 0,
    color             VARCHAR(6)   NOT NULL DEFAULT '',
    target_amount     BIGINT       NOT NULL,
    initial_amount    BIGINT       NOT NULL DEFAULT 0,
    target_unix_time  BIGINT       NOT NULL DEFAULT 0,
    separate_money    BOOLEAN      NOT NULL DEFAULT FALSE,
    account_id        BIGINT       NOT NULL DEFAULT 0,
    status            VARCHAR(16)  NOT NULL DEFAULT 'active',
    display_order     INTEGER      NOT NULL DEFAULT 0,
    created_unix_time BIGINT       NOT NULL DEFAULT 0,
    updated_unix_time BIGINT       NOT NULL DEFAULT 0,
    deleted_unix_time BIGINT       NOT NULL DEFAULT 0,
    CHECK (target_amount > 0),
    CHECK (initial_amount >= 0)
);

CREATE INDEX idx_finance_goal_uid_deleted ON finance_goal (uid, deleted);

CREATE TABLE finance_goal_contribution (
    contribution_id   BIGINT NOT NULL PRIMARY KEY,
    uid               BIGINT NOT NULL,
    goal_id           BIGINT NOT NULL,
    transaction_id    BIGINT NOT NULL,
    amount            BIGINT NOT NULL,
    created_unix_time BIGINT NOT NULL DEFAULT 0,
    CHECK (amount <> 0)
);

-- A transaction counts toward at most one goal.
CREATE UNIQUE INDEX uqe_finance_goal_contribution_transaction ON finance_goal_contribution (uid, transaction_id);
CREATE INDEX idx_finance_goal_contribution_goal ON finance_goal_contribution (goal_id);

-- +goose Down
DROP TABLE finance_goal_contribution;
DROP TABLE finance_goal;
