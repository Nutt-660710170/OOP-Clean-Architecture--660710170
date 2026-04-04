-- 002_seed_coffees.sql
-- เพิ่มเมนูกาแฟตัวอย่าง

INSERT INTO coffees (id, name, price, emoji) VALUES
    ('espresso', 'Espresso', 45.0, '☕'),
    ('americano', 'Americano', 50.0, '🖤'),
    ('latte', 'Latte', 60.0, '🤎'),
    ('cappuccino', 'Cappuccino', 60.0, '🥛'),
    ('flat-white', 'Flat White', 65.0, '🍶'),
    ('macchiato', 'Macchiato', 55.0, '🫧');
