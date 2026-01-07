import React, { useState } from 'react';
import { GlassCard } from '../ui/GlassCard';
import { GlassButton } from '../ui/GlassButton';
import { notifiersApi } from '../../services/api';

interface WebhookFormProps {
  selectedVendors: string[];
  onSuccess?: () => void;
}

export const WebhookForm: React.FC<WebhookFormProps> = ({ selectedVendors, onSuccess }) => {
  const [formData, setFormData] = useState({
    name: '',
    owner: '',
    type: 'generic' as 'slack' | 'generic',
    url: '',
  });

  const [loading, setLoading] = useState(false);
  const [testingConfig, setTestingConfig] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<{ success: boolean; message: string } | null>(null);
  const [notifierId, setNotifierId] = useState<string | null>(null);
  const [creationError, setCreationError] = useState(false);

  const webhookTypes = [
    { value: 'generic', label: 'REST API', icon: '🔗', placeholder: 'https://your-api.com/webhook' },
    { value: 'slack', label: 'Slack', icon: '💬', placeholder: 'https://hooks.slack.com/services/YOUR/WEBHOOK/URL' },
  ];

  const selectedType = webhookTypes.find((t) => t.value === formData.type);

  const handleTestConfig = async () => {
    if (!formData.url) {
      setTestResult({ success: false, message: 'Please enter a webhook URL' });
      return;
    }

    setTestingConfig(true);
    setTestResult(null);
    setCreationError(false);

    try {
      await notifiersApi.testConfig({
        name: formData.name || 'Test',
        type: formData.type,
        url: formData.url,
        config: {},
      });
      setTestResult({
        success: true,
        message: '✅ Test successful! Your webhook URL is working correctly.',
      });
    } catch (error: any) {
      setTestResult({
        success: false,
        message: error.response?.data?.details || 'Test failed. Please check your URL.',
      });
    } finally {
      setTestingConfig(false);
    }
  };

  const handleCreate = async () => {
    if (!formData.name || !formData.url || !formData.owner) {
      setTestResult({ success: false, message: 'Please fill in all fields' });
      return;
    }

    if (selectedVendors.length === 0) {
      setTestResult({ success: false, message: 'Please select at least one vendor' });
      return;
    }

    setLoading(true);
    setTestResult(null);
    setCreationError(false);

    try {
      const result = await notifiersApi.create({
        name: formData.name,
        owner: formData.owner,
        type: formData.type,
        url: formData.url,
        config: {},
        vendor_ids: selectedVendors,
      });

      setNotifierId(result.notifier.id);
      setTestResult({
        success: true,
        message: `✅ ${result.message}`,
      });
      
      if (onSuccess) {
        onSuccess();
      }
    } catch (error: any) {
      setCreationError(true);
      setTestResult({
        success: false,
        message: error.response?.data?.details || error.response?.data?.error || 'Failed to create notifier',
      });
    } finally {
      setLoading(false);
    }
  };

  const handleReset = () => {
    setNotifierId(null);
    setFormData({ name: '', owner: '', type: 'generic', url: '' });
    setTestResult(null);
    setCreationError(false);
  };

  const handleTest = async () => {
    if (!notifierId) return;

    setTesting(true);
    setTestResult(null);

    try {
      await notifiersApi.test(notifierId);
      setTestResult({
        success: true,
        message: '✅ Test notification sent successfully! Check your destination.',
      });
    } catch (error: any) {
      setTestResult({
        success: false,
        message: error.response?.data?.details || 'Test failed. Please check your URL.',
      });
    } finally {
      setTesting(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Create Notifier */}
      <GlassCard>
        <h3 className="text-xl font-semibold text-white mb-6">Configure Notifier</h3>

        <div className="space-y-6">
          {/* Notifier Name */}
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              Notifier Name
            </label>
            <input
              type="text"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              placeholder="My Production Alerts"
              disabled={notifierId !== null && !creationError}
              className="w-full glass px-4 py-3 rounded-xl bg-gray-800/50 text-white placeholder-gray-500 outline-none focus:ring-2 focus:ring-white transition-all disabled:opacity-50 disabled:cursor-not-allowed"
            />
          </div>

          {/* Owner */}
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              Owner
            </label>
            <input
              type="text"
              value={formData.owner}
              onChange={(e) => setFormData({ ...formData, owner: e.target.value })}
              placeholder="Team DevOps"
              disabled={notifierId !== null && !creationError}
              className="w-full glass px-4 py-3 rounded-xl bg-gray-800/50 text-white placeholder-gray-500 outline-none focus:ring-2 focus:ring-white transition-all disabled:opacity-50 disabled:cursor-not-allowed"
            />
          </div>

          {/* Notification Type */}
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              Notification Channel
            </label>
            <div className="grid grid-cols-2 gap-3">
              {webhookTypes.map((type) => (
                <button
                  key={type.value}
                  onClick={() => setFormData({ ...formData, type: type.value as any })}
                  disabled={notifierId !== null && !creationError}
                  className={`
                    glass p-4 rounded-xl text-center transition-all
                    ${formData.type === type.value
                      ? 'ring-2 ring-white bg-gray-800/50'
                      : 'hover:bg-gray-800/50'
                    }
                    ${(notifierId !== null && !creationError) ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'}
                  `}
                >
                  <div className="text-3xl mb-2">{type.icon}</div>
                  <div className="text-sm font-medium text-white">{type.label}</div>
                </button>
              ))}
            </div>
          </div>

          {/* Webhook URL */}
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              Webhook URL
            </label>
            <input
              type="url"
              value={formData.url}
              onChange={(e) => setFormData({ ...formData, url: e.target.value })}
              placeholder={selectedType?.placeholder}
              disabled={notifierId !== null && !creationError}
              className="w-full glass px-4 py-3 rounded-xl bg-gray-800/50 text-white placeholder-gray-500 outline-none focus:ring-2 focus:ring-white transition-all disabled:opacity-50 disabled:cursor-not-allowed"
            />
            <p className="mt-2 text-xs text-gray-400">
              We'll send notifications to this URL when outages are detected for selected vendors
            </p>
          </div>

          {/* Test Result */}
          {testResult && (
            <div
              className={`
                glass p-4 rounded-xl animate-scale-in
                ${testResult.success ? 'bg-green-900/30 border-green-500/30' : 'bg-red-900/30 border-red-500/30'}
              `}
            >
              <div className="flex items-start gap-3">
                <div className="flex-shrink-0">
                  {testResult.success ? (
                    <svg className="w-6 h-6 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  ) : (
                    <svg className="w-6 h-6 text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  )}
                </div>
                <div className="flex-1">
                  <p className={`text-sm font-medium ${testResult.success ? 'text-green-300' : 'text-red-300'}`}>
                    {testResult.message}
                  </p>
                </div>
              </div>
            </div>
          )}

          {/* Actions */}
          <div className="flex flex-col sm:flex-row gap-3">
            {!notifierId || creationError ? (
              <>
                <GlassButton
                  variant="secondary"
                  onClick={handleTestConfig}
                  loading={testingConfig}
                  disabled={!formData.url}
                  className="flex-1"
                >
                  🧪 Test URL
                </GlassButton>
                <GlassButton
                  variant="primary"
                  onClick={handleCreate}
                  loading={loading}
                  className="flex-1"
                >
                  Create Notifier
                </GlassButton>
              </>
            ) : (
              <>
                <GlassButton
                  variant="success"
                  onClick={handleTest}
                  loading={testing}
                  className="flex-1"
                >
                  🧪 Test Again
                </GlassButton>
                <GlassButton
                  variant="secondary"
                  onClick={handleReset}
                  className="flex-1"
                >
                  ➕ Create Another
                </GlassButton>
              </>
            )}
          </div>
        </div>
      </GlassCard>

      {/* Help Text */}
      <GlassCard className="bg-gray-800/20">
        <h4 className="text-sm font-semibold text-gray-300 mb-2">💡 How It Works</h4>
        <ul className="text-sm text-gray-400 space-y-2">
          <li>• Select vendors you want to monitor on the left</li>
          <li>• Configure your notification destination (Slack or REST API)</li>
          <li>• Test the notifier to ensure it works</li>
          <li>• Save the UUID shown in the success message for future reference</li>
        </ul>
      </GlassCard>
    </div>
  );
};
