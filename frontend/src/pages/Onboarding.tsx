import React, { useEffect, useState } from 'react';
import { GlassCard } from '../components/ui/GlassCard';
import { VendorGrid } from '../components/vendor/VendorGrid';
import { WebhookForm } from '../components/webhook/WebhookForm';
import { NotifierList } from '../components/notifier/NotifierList';
import { vendorsApi, Vendor } from '../services/api';

export const Onboarding: React.FC = () => {
  const [vendors, setVendors] = useState<Vendor[]>([]);
  const [selectedVendorIds, setSelectedVendorIds] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshNotifiers, setRefreshNotifiers] = useState(0);
  const [showCreateForm, setShowCreateForm] = useState(false);

  useEffect(() => {
    loadVendors();
  }, []);

  const loadVendors = async () => {
    try {
      const data = await vendorsApi.getAll();
      setVendors(data);
    } catch (error) {
      console.error('Failed to load vendors:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleNotifierSuccess = () => {
    setRefreshNotifiers(prev => prev + 1);
    setShowCreateForm(false);
    // Reset selection
    setSelectedVendorIds([]);
  };

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="glass p-8 rounded-2xl">
          <div className="animate-spin h-12 w-12 border-4 border-white border-t-transparent rounded-full mx-auto" />
          <p className="text-gray-300 mt-4">Loading vendors...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen py-8 px-4 sm:px-6 lg:px-8">
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="text-center mb-8 animate-fade-in">
          <h1 className="text-4xl sm:text-5xl font-bold text-white mb-2">
            Outkast
          </h1>
          <p className="text-lg text-gray-300">
            Monitor SaaS outages and get notified instantly
          </p>
        </div>

        {/* Main Content */}
        <div className="animate-fade-in">
          {showCreateForm ? (
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
              {/* Left Side - Vendor Selection */}
              <div className="lg:col-span-2 space-y-6">
                <GlassCard>
                  <h2 className="text-2xl font-bold text-white mb-2">
                    Choose Vendors to Monitor
                  </h2>
                  <p className="text-gray-400 mb-6">
                    Select the SaaS services you depend on
                  </p>

                  <VendorGrid
                    vendors={vendors}
                    selectedVendorIds={selectedVendorIds}
                    onSelectionChange={setSelectedVendorIds}
                  />
                </GlassCard>
              </div>

              {/* Right Side - Notifier Configuration */}
              <div className="lg:col-span-1 space-y-6">
                <div className="sticky top-8 space-y-6">
                  <div className="flex justify-between items-center mb-2">
                    <h3 className="text-xl font-semibold text-white">Create Notifier</h3>
                    <button 
                      onClick={() => setShowCreateForm(false)}
                      className="text-gray-400 hover:text-white transition-colors"
                    >
                      Cancel
                    </button>
                  </div>
                  <WebhookForm 
                    selectedVendors={selectedVendorIds} 
                    onSuccess={handleNotifierSuccess}
                  />
                </div>
              </div>
            </div>
          ) : (
            <div className="max-w-5xl mx-auto">
              <NotifierList 
                key={refreshNotifiers} 
                onCreateClick={() => setShowCreateForm(true)} 
              />
            </div>
          )}
        </div>

        {/* Footer Info */}
        <div className="mt-12 text-center">
          <GlassCard className="max-w-4xl mx-auto bg-gray-800/20">
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-6">
              <div>
                <div className="text-3xl mb-2">🔍</div>
                <h3 className="font-semibold text-white mb-1">Auto-Monitoring</h3>
                <p className="text-sm text-gray-400">
                  Status checks every 5 minutes
                </p>
              </div>
              <div>
                <div className="text-3xl mb-2">⚡</div>
                <h3 className="font-semibold text-white mb-1">Instant Alerts</h3>
                <p className="text-sm text-gray-400">
                  Notified within minutes
                </p>
              </div>
              <div>
                <div className="text-3xl mb-2">🔧</div>
                <h3 className="font-semibold text-white mb-1">Easy Management</h3>
                <p className="text-sm text-gray-400">
                  Update via API anytime
                </p>
              </div>
            </div>
          </GlassCard>
        </div>
      </div>
    </div>
  );
};
