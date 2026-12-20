-- An explicit recovery check can retire an unposted request. Never edit a sale.
CREATE TABLE app.closed_checkout_requests (
    actor_id uuid NOT NULL REFERENCES app.users(id),
    request_id uuid NOT NULL,
    closed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(actor_id,request_id)
);
CREATE TRIGGER immutable_checkout_closure BEFORE UPDATE OR DELETE ON app.closed_checkout_requests
FOR EACH ROW EXECUTE FUNCTION app.deny_mutation();
