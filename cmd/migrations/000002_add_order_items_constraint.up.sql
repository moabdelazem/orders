-- Create function to check order has items
CREATE OR REPLACE FUNCTION check_order_has_items()
RETURNS TRIGGER AS $$
BEGIN
    IF (SELECT COUNT(*) FROM order_items WHERE order_id = NEW.id) = 0 THEN
        RAISE EXCEPTION 'Order must have at least one item';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create constraint trigger that runs after insert/update
CREATE CONSTRAINT TRIGGER ensure_order_has_items
AFTER INSERT OR UPDATE ON orders
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW
EXECUTE FUNCTION check_order_has_items();