import axios from 'axios';

// Use relative path - works with any host/proxy since frontend is served from same origin
const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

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
  owner: string;
  type: 'slack' | 'generic';
  url: string;
  config: Record<string, string>;
  vendor_ids: string[];
  is_active: boolean;
  created_at: string;
  updated_at: string;
  last_notification_success?: boolean;
  last_notification_at?: string;
}

export const vendorsApi = {
  getAll: async (): Promise<Vendor[]> => {
    const { data } = await api.get<{ vendors: Vendor[] }>('/vendors');
    return data.vendors || [];
  },

  getById: async (id: string): Promise<Vendor> => {
    const { data } = await api.get<{ vendor: Vendor }>(`/vendors/${id}`);
    return data.vendor;
  },
};

export const notifiersApi = {
  getAll: async (): Promise<Notifier[]> => {
    const { data } = await api.get<{ notifiers: Notifier[] }>('/notifiers');
    return data.notifiers || [];
  },

  create: async (notifier: {
    name: string;
    owner: string;
    type: string;
    url: string;
    config?: Record<string, string>;
    vendor_ids: string[];
  }): Promise<{ notifier: Notifier; message: string }> => {
    const { data } = await api.post<{ notifier: Notifier; message: string }>('/notifiers', notifier);
    return data;
  },

  testConfig: async (notifier: {
    name: string;
    type: string;
    url: string;
    config?: Record<string, string>;
  }): Promise<void> => {
    await api.post('/notifiers/test', notifier);
  },

  test: async (id: string): Promise<void> => {
    await api.post(`/notifiers/${id}/test`);
  },

  delete: async (ids: string): Promise<{ message: string; count: number }> => {
    const { data } = await api.delete<{ message: string; count: number }>('/notifiers', {
      data: { ids },
    });
    return data;
  },
};

export default api;
