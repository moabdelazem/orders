DROP TRIGGER IF EXISTS ensure_order_has_items ON orders;

DROP FUNCTION IF EXISTS check_order_has_items ();