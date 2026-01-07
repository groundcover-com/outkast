-- Add Okta vendor
INSERT INTO vendors (id, name, slug, description, website, status_page, logo_url, category) VALUES
    ('okta', 'Okta', 'okta', 'Identity and access management', 'https://www.okta.com', 'https://status.okta.com', 'https://cdn.brandfetch.io/okta.com/w/400/h/400', 'identity')
ON CONFLICT (id) DO NOTHING;
