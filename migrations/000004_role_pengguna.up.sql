ALTER TABLE pengguna
ADD COLUMN role ENUM('pengurus', 'admin')
NOT NULL DEFAULT 'pengurus'
AFTER password_hash;