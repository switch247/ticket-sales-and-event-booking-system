CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL REFERENCES organizer_profiles(id) ON DELETE RESTRICT,
    title VARCHAR(200) NOT NULL,
    slug VARCHAR(220) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    category VARCHAR(20) NOT NULL DEFAULT 'other'
        CHECK (category IN ('concert', 'conference', 'workshop', 'sports', 'other')),
    venue VARCHAR(255) NOT NULL,
    city VARCHAR(120) NOT NULL DEFAULT 'Addis Ababa',
    country VARCHAR(120) NOT NULL DEFAULT 'Ethiopia',
    location_url TEXT,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    timezone VARCHAR(64) NOT NULL DEFAULT 'Africa/Addis_Ababa',
    cover_image_url TEXT,
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    featured_until TIMESTAMPTZ,
    is_trending BOOLEAN NOT NULL DEFAULT FALSE,
    popularity_score BIGINT NOT NULL DEFAULT 0,
    min_age INTEGER NOT NULL DEFAULT 0,
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    short_code VARCHAR(16),
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published', 'cancelled')),
    published_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_events_time_range CHECK (end_at > start_at)
);

CREATE INDEX idx_events_public_catalog ON events (status, start_at) WHERE status = 'published';
CREATE INDEX idx_events_organizer ON events (organizer_id, created_at DESC);
CREATE INDEX idx_events_category ON events (category) WHERE status = 'published';
CREATE INDEX idx_events_title_trgm ON events USING GIN (title gin_trgm_ops);

CREATE TABLE ticket_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    description TEXT,
    price_minor BIGINT NOT NULL CHECK (price_minor >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    quantity_total INTEGER NOT NULL CHECK (quantity_total > 0),
    quantity_sold INTEGER NOT NULL DEFAULT 0 CHECK (quantity_sold >= 0),
    sale_start TIMESTAMPTZ NOT NULL,
    sale_end TIMESTAMPTZ NOT NULL,
    max_per_order INTEGER NOT NULL DEFAULT 10 CHECK (max_per_order > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_ticket_types_quantity CHECK (quantity_sold <= quantity_total),
    CONSTRAINT chk_ticket_types_sale_window CHECK (sale_end > sale_start),
    CONSTRAINT uq_ticket_types_event_name UNIQUE (event_id, name)
);

CREATE INDEX idx_ticket_types_event ON ticket_types (event_id, sort_order);

CREATE TABLE event_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    assignment_role VARCHAR(20) NOT NULL CHECK (assignment_role IN ('pos', 'scanner')),
    assigned_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_event_assignments UNIQUE (event_id, user_id, assignment_role)
);

CREATE INDEX idx_event_assignments_user ON event_assignments (user_id, assignment_role);
CREATE INDEX idx_event_assignments_event ON event_assignments (event_id, assignment_role);

CREATE TRIGGER trg_events_updated_at
    BEFORE UPDATE ON events
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_ticket_types_updated_at
    BEFORE UPDATE ON ticket_types
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
