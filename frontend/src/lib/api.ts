// Use relative path - works with any host/proxy since frontend is served from same origin
const API_BASE_URL = '/api';

export interface Vendor {
  id: string;
  name: string;
  slug: string;
  description: string;
  website: string;
  status_page: string;
  logo_url: string;
  category: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface Notifier {
  id: string;
  name: string;
  type: 'slack' | 'generic';
  url: string;
  config: Record<string, string>;
  vendor_ids: string[];
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export const api = {
  // Vendors
  async getVendors(): Promise<Vendor[]> {
    const response = await fetch(`${API_BASE_URL}/vendors`);
    if (!response.ok) throw new Error('Failed to fetch vendors');
    const data = await response.json();
    return data.vendors;
  },

  // Notifiers
  async createNotifier(notifier: {
    name: string;
    type: string;
    url: string;
    config: Record<string, string>;
    vendor_ids: string[];
  }): Promise<{ notifier: Notifier; message: string }> {
    const response = await fetch(`${API_BASE_URL}/notifiers`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(notifier),
    });
    if (!response.ok) throw new Error('Failed to create notifier');
    return await response.json();
  },

  async testNotifier(notifierId: string): Promise<void> {
    const response = await fetch(`${API_BASE_URL}/notifiers/${notifierId}/test`, {
      method: 'POST',
    });
    if (!response.ok) throw new Error('Failed to test notifier');
  },

  async deleteNotifiers(ids: string): Promise<{ message: string; count: number }> {
    const response = await fetch(`${API_BASE_URL}/notifiers`, {
      method: 'DELETE',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids }),
    });
    if (!response.ok) throw new Error('Failed to delete notifiers');
    return await response.json();
  },
};

