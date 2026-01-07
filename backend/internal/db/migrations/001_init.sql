-- Create vendors table
CREATE TABLE IF NOT EXISTS vendors (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    description TEXT,
    website TEXT,
    status_page TEXT,
    logo_url TEXT,
    category TEXT,
    is_active INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Create notifiers table (simplified - no users)
CREATE TABLE IF NOT EXISTS notifiers (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    url TEXT NOT NULL,
    config TEXT DEFAULT '{}',
    vendor_ids TEXT DEFAULT '[]',
    is_active INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Create outages table
CREATE TABLE IF NOT EXISTS outages (
    id TEXT PRIMARY KEY,
    vendor_id TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    severity TEXT NOT NULL,
    status TEXT NOT NULL,
    started_at DATETIME NOT NULL,
    resolved_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (vendor_id) REFERENCES vendors(id) ON DELETE CASCADE
);

-- Create notifications table
CREATE TABLE IF NOT EXISTS notifications (
    id TEXT PRIMARY KEY,
    outage_id TEXT NOT NULL,
    notifier_id TEXT NOT NULL,
    success INTEGER DEFAULT 0,
    error TEXT,
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (outage_id) REFERENCES outages(id) ON DELETE CASCADE,
    FOREIGN KEY (notifier_id) REFERENCES notifiers(id) ON DELETE CASCADE,
    UNIQUE(outage_id, notifier_id)
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_vendors_slug ON vendors(slug);
CREATE INDEX IF NOT EXISTS idx_vendors_is_active ON vendors(is_active);
CREATE INDEX IF NOT EXISTS idx_notifiers_is_active ON notifiers(is_active);
CREATE INDEX IF NOT EXISTS idx_outages_vendor_id ON outages(vendor_id);
CREATE INDEX IF NOT EXISTS idx_outages_started_at ON outages(started_at);

-- Insert sample vendors
INSERT INTO vendors (id, name, slug, description, website, status_page, logo_url, category) VALUES
    ('stripe', 'Stripe', 'stripe', 'Payment processing platform', 'https://stripe.com', 'https://www.stripestatus.com', 'https://cdn.brandfetch.io/stripe.com/w/400/h/400', 'payments'),
    ('aws', 'Amazon Web Services', 'aws', 'Cloud computing services', 'https://aws.amazon.com', 'https://health.aws.amazon.com/health/status', 'https://cdn.brandfetch.io/aws.amazon.com/w/400/h/400', 'infrastructure'),
    ('github', 'GitHub', 'github', 'Code hosting platform', 'https://github.com', 'https://www.githubstatus.com', 'https://cdn.brandfetch.io/github.com/w/400/h/400', 'developer-tools'),
    ('datadog', 'Datadog', 'datadog', 'Monitoring and analytics', 'https://www.datadoghq.com', 'https://status.datadoghq.com', 'https://cdn.brandfetch.io/datadoghq.com/w/400/h/400', 'monitoring'),
    ('slack', 'Slack', 'slack', 'Team communication platform', 'https://slack.com', 'https://status.slack.com', 'https://cdn.brandfetch.io/slack.com/w/400/h/400', 'communication'),
    ('vercel', 'Vercel', 'vercel', 'Frontend cloud platform', 'https://vercel.com', 'https://www.vercel-status.com', 'https://cdn.brandfetch.io/vercel.com/w/400/h/400', 'hosting'),
    ('openai', 'OpenAI', 'openai', 'AI research and deployment', 'https://openai.com', 'https://status.openai.com', 'https://cdn.brandfetch.io/openai.com/w/400/h/400', 'ai'),
    ('cloudflare', 'Cloudflare', 'cloudflare', 'Web performance and security', 'https://www.cloudflare.com', 'https://www.cloudflarestatus.com', 'https://cdn.brandfetch.io/cloudflare.com/w/400/h/400', 'infrastructure'),
    ('jumpcloud', 'JumpCloud', 'jumpcloud', 'Directory-as-a-Service platform', 'https://jumpcloud.com', 'https://status.jumpcloud.com', 'https://cdn.brandfetch.io/jumpcloud.com/w/400/h/400', 'identity'),
    ('linear', 'Linear', 'linear', 'Issue tracking and project management', 'https://linear.app', 'https://linearstatus.com', 'https://cdn.brandfetch.io/linear.app/w/400/h/400', 'developer-tools'),
    ('quay', 'Quay.io', 'quay', 'Container registry service', 'https://quay.io', 'https://status.quay.io', 'https://cdn.brandfetch.io/quay.io/w/400/h/400', 'developer-tools'),
    ('gcp', 'Google Cloud Platform', 'gcp', 'Cloud computing services', 'https://cloud.google.com', 'https://status.cloud.google.com', 'https://cdn.brandfetch.io/cloud.google.com/w/400/h/400', 'infrastructure'),
    ('azure', 'Microsoft Azure', 'azure', 'Cloud computing platform', 'https://azure.microsoft.com', 'https://status.azure.com', 'https://cdn.brandfetch.io/azure.microsoft.com/w/400/h/400', 'infrastructure'),
    ('anthropic', 'Anthropic', 'anthropic', 'AI research and products', 'https://anthropic.com', 'https://status.anthropic.com', 'https://cdn.brandfetch.io/anthropic.com/w/400/h/400', 'ai')
ON CONFLICT (id) DO NOTHING;
