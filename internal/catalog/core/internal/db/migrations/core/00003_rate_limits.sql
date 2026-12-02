-- +goose Up
-- Fixed-window counters shared by every server instance. UNLOGGED: counts may
-- reset after a database crash, and replicas do not carry them.
CREATE UNLOGGED TABLE rate_limits(
  key bytea NOT NULL,
  window_start timestamptz NOT NULL,
  hits integer NOT NULL,
  PRIMARY KEY(key, window_start)
);
-- +goose Down
DROP TABLE rate_limits;
