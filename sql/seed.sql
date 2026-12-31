-- 3 data lapangan awal. ON CONFLICT (name) DO NOTHING membuat
-- file ini aman dijalankan ulang: lapangan yang sudah ada
-- tidak akan dibuat duplikat dan id-nya tidak berubah.

INSERT INTO courts (name, type) VALUES
    ('Lapangan Futsal A', 'futsal'),
    ('Lapangan Badminton B', 'badminton'),
    ('Lapangan Basket C', 'basket')
ON CONFLICT (name) DO NOTHING;
