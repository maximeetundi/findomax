-- Enable PostGIS extension
CREATE EXTENSION IF NOT EXISTS postgis;

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) DEFAULT 'user',
    
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    phone VARCHAR(50),
    preferred_language VARCHAR(5) DEFAULT 'en',
    
    is_active BOOLEAN DEFAULT true,
    verified_by_admin BOOLEAN DEFAULT false,
    email_verified BOOLEAN DEFAULT false
);

CREATE INDEX idx_users_deleted_at ON users(deleted_at);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);

-- Create police_offices table
CREATE TABLE IF NOT EXISTS police_offices (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) UNIQUE,
    
    country VARCHAR(100) NOT NULL,
    city VARCHAR(100) NOT NULL,
    address TEXT,
    location GEOMETRY(Point, 4326),
    
    phone VARCHAR(50),
    email VARCHAR(255),
    working_hours VARCHAR(255),
    
    is_active BOOLEAN DEFAULT true
);

CREATE INDEX idx_police_offices_deleted_at ON police_offices(deleted_at);
CREATE INDEX idx_police_offices_country ON police_offices(country);
CREATE INDEX idx_police_offices_city ON police_offices(city);
CREATE INDEX idx_police_offices_location ON police_offices USING GIST(location);

-- Create announcements table
CREATE TABLE IF NOT EXISTS announcements (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    type VARCHAR(10) NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    
    title VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    
    country VARCHAR(100) NOT NULL,
    city VARCHAR(100) NOT NULL,
    neighborhood VARCHAR(100),
    address TEXT,
    location GEOMETRY(Point, 4326),
    
    lost_found_date TIMESTAMP WITH TIME ZONE,
    
    images JSONB,
    documents JSONB,
    
    contact_phone VARCHAR(50),
    contact_email VARCHAR(255),
    
    deposited_police BOOLEAN DEFAULT false,
    police_office_id INTEGER REFERENCES police_offices(id),
    police_officer_note TEXT,
    
    promoted BOOLEAN DEFAULT false,
    promoted_until TIMESTAMP WITH TIME ZONE,
    
    user_id INTEGER REFERENCES users(id),
    is_guest_post BOOLEAN DEFAULT false,
    guest_email VARCHAR(255)
);

CREATE INDEX idx_announcements_deleted_at ON announcements(deleted_at);
CREATE INDEX idx_announcements_type ON announcements(type);
CREATE INDEX idx_announcements_status ON announcements(status);
CREATE INDEX idx_announcements_category ON announcements(category);
CREATE INDEX idx_announcements_country ON announcements(country);
CREATE INDEX idx_announcements_city ON announcements(city);
CREATE INDEX idx_announcements_deposited_police ON announcements(deposited_police);
CREATE INDEX idx_announcements_promoted ON announcements(promoted);
CREATE INDEX idx_announcements_user_id ON announcements(user_id);
CREATE INDEX idx_announcements_location ON announcements USING GIST(location);

-- Create transactions table
CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    type VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    
    amount NUMERIC(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    
    user_id INTEGER NOT NULL REFERENCES users(id),
    announcement_id INTEGER REFERENCES announcements(id),
    
    payment_method VARCHAR(50),
    payment_id VARCHAR(255),
    payment_metadata JSONB
);

CREATE INDEX idx_transactions_deleted_at ON transactions(deleted_at);
CREATE INDEX idx_transactions_user_id ON transactions(user_id);
CREATE INDEX idx_transactions_announcement_id ON transactions(announcement_id);

-- Create activities table (audit log)
CREATE TABLE IF NOT EXISTS activities (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    user_id INTEGER REFERENCES users(id),
    ip_address VARCHAR(45),
    user_agent TEXT,
    
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50),
    entity_id INTEGER,
    description TEXT,
    
    announcement_id INTEGER REFERENCES announcements(id),
    metadata JSONB
);

CREATE INDEX idx_activities_deleted_at ON activities(deleted_at);
CREATE INDEX idx_activities_user_id ON activities(user_id);
CREATE INDEX idx_activities_action ON activities(action);
CREATE INDEX idx_activities_announcement_id ON activities(announcement_id);

-- Create otp_codes table
CREATE TABLE IF NOT EXISTS otp_codes (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    email VARCHAR(255) NOT NULL,
    code VARCHAR(6) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used BOOLEAN DEFAULT false
);

CREATE INDEX idx_otp_codes_deleted_at ON otp_codes(deleted_at);
CREATE INDEX idx_otp_codes_email ON otp_codes(email);

-- Create password_resets table
CREATE TABLE IF NOT EXISTS password_resets (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    user_id INTEGER NOT NULL REFERENCES users(id),
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used BOOLEAN DEFAULT false
);

CREATE INDEX idx_password_resets_deleted_at ON password_resets(deleted_at);
CREATE INDEX idx_password_resets_token ON password_resets(token);

-- Insert seed data: Admin user
-- Password: Admin123!
INSERT INTO users (email, password_hash, role, first_name, last_name, is_active, verified_by_admin, email_verified)
VALUES (
    'admin@findomax.com',
    '$2a$10$YourHashedPasswordHere', -- You'll need to generate this with bcrypt
    'admin',
    'Admin',
    'User',
    true,
    true,
    true
) ON CONFLICT (email) DO NOTHING;

-- Insert sample police offices
INSERT INTO police_offices (name, code, country, city, address, location, phone, email, working_hours, is_active)
VALUES
    ('Paris Central Police Station', 'PARIS-001', 'France', 'Paris', '1 Rue de la Cité, 75001 Paris', ST_SetSRID(ST_MakePoint(2.3488, 48.8566), 4326), '+33 1 23 45 67 89', 'paris-central@police.fr', 'Mon-Sun: 24/7', true),
    ('Lyon Police Headquarters', 'LYON-001', 'France', 'Lyon', '47 Rue de la Charité, 69002 Lyon', ST_SetSRID(ST_MakePoint(4.8357, 45.7640), 4326), '+33 4 78 12 34 56', 'lyon-hq@police.fr', 'Mon-Fri: 8am-8pm', true),
    ('Marseille Police Station', 'MARSEILLE-001', 'France', 'Marseille', '2 Rue Antoine Becker, 13001 Marseille', ST_SetSRID(ST_MakePoint(5.3698, 43.2965), 4326), '+33 4 91 23 45 67', 'marseille@police.fr', 'Mon-Sun: 24/7', true)
ON CONFLICT (code) DO NOTHING;

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for all tables
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_announcements_updated_at BEFORE UPDATE ON announcements FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_police_offices_updated_at BEFORE UPDATE ON police_offices FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_transactions_updated_at BEFORE UPDATE ON transactions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_activities_updated_at BEFORE UPDATE ON activities FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_otp_codes_updated_at BEFORE UPDATE ON otp_codes FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_password_resets_updated_at BEFORE UPDATE ON password_resets FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
