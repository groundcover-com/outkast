import React, { useEffect, useState } from 'react';
import { GlassCard } from '../ui/GlassCard';
import { GlassButton } from '../ui/GlassButton';
import { notifiersApi, Notifier, vendorsApi, Vendor } from '../../services/api';

interface NotifierListProps {
  onCreateClick: () => void;
}

export const NotifierList: React.FC<NotifierListProps> = ({ onCreateClick }) => {
  const [notifiers, setNotifiers] = useState<Notifier[]>([]);
  const [vendors, setVendors] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [expandedVendorIds, setExpandedVendorIds] = useState<Set<string>>(new Set());
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [notifiersData, vendorsData] = await Promise.all([
        notifiersApi.getAll(),
        vendorsApi.getAll(),
      ]);
      
      setNotifiers(notifiersData);
      
      const vendorMap: Record<string, string> = {};
      vendorsData.forEach((v: Vendor) => {
        vendorMap[v.id] = v.name;
      });
      setVendors(vendorMap);
    } catch (error) {
      console.error('Failed to load data:', error);
    } finally {
      setLoading(false);
    }
  };

  const formatTimeAgo = (dateString?: string) => {
    if (!dateString) return 'Never';
    const date = new Date(dateString);
    const now = new Date();
    const seconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    if (seconds < 60) return 'Just now';
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return `${minutes}m ago`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours}h ago`;
    const days = Math.floor(hours / 24);
    return `${days}d ago`;
  };

  const toggleSelection = (id: string) => {
    const newSelected = new Set(selectedIds);
    if (newSelected.has(id)) {
      newSelected.delete(id);
    } else {
      newSelected.add(id);
    }
    setSelectedIds(newSelected);
  };

  const toggleExpandVendors = (e: React.MouseEvent, id: string) => {
    e.stopPropagation();
    const newExpanded = new Set(expandedVendorIds);
    if (newExpanded.has(id)) {
      newExpanded.delete(id);
    } else {
      newExpanded.add(id);
    }
    setExpandedVendorIds(newExpanded);
  };

  const handleDelete = async () => {
    if (selectedIds.size === 0) return;
    
    if (!confirm(`Are you sure you want to delete ${selectedIds.size} notifier(s)?`)) {
      return;
    }

    setDeleting(true);
    try {
      await notifiersApi.delete(Array.from(selectedIds).join(','));
      await loadData();
      setSelectedIds(new Set());
    } catch (error) {
      console.error('Failed to delete notifiers:', error);
      alert('Failed to delete notifiers');
    } finally {
      setDeleting(false);
    }
  };

  if (loading) {
    return (
      <div className="flex justify-center p-8">
        <div className="animate-spin h-8 w-8 border-4 border-white border-t-transparent rounded-full" />
      </div>
    );
  }

  if (notifiers.length === 0) {
    return (
      <GlassCard className="text-center py-12">
        <div className="mb-4 text-4xl">📭</div>
        <h3 className="text-xl font-semibold text-white mb-2">No Notifiers Yet</h3>
        <p className="text-gray-400 mb-6">Create your first notifier to start receiving alerts.</p>
        <GlassButton variant="primary" onClick={onCreateClick}>
          Create Notifier
        </GlassButton>
      </GlassCard>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center mb-4">
        <h3 className="text-xl font-semibold text-white">Active Notifiers</h3>
        <div className="flex gap-2">
          {selectedIds.size > 0 && (
            <GlassButton 
              variant="secondary" 
              onClick={handleDelete}
              loading={deleting}
              className="bg-red-900/30 hover:bg-red-900/50 text-red-300 border-red-500/30"
            >
              🗑️ Delete ({selectedIds.size})
            </GlassButton>
          )}
          <GlassButton variant="primary" onClick={onCreateClick} className="text-sm">
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
            </svg>
            New Notifier
          </GlassButton>
        </div>
      </div>

      {notifiers.map((notifier) => (
        <GlassCard 
          key={notifier.id} 
          className={`
            relative overflow-hidden transition-all cursor-pointer
            ${selectedIds.has(notifier.id) ? 'ring-2 ring-blue-500 bg-blue-900/20' : ''}
          `}
          onClick={() => toggleSelection(notifier.id)}
        >
          <div className="flex flex-col md:flex-row md:items-center gap-4">
            {/* Checkbox */}
            <div className="flex-shrink-0 flex items-center justify-center">
              <div className={`
                w-5 h-5 rounded border flex items-center justify-center transition-colors
                ${selectedIds.has(notifier.id) 
                  ? 'bg-blue-500 border-blue-500' 
                  : 'border-gray-600 bg-gray-800/50'}
              `}>
                {selectedIds.has(notifier.id) && (
                  <svg className="w-3.5 h-3.5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
                  </svg>
                )}
              </div>
            </div>

            {/* Status Icon */}
            <div className="flex-shrink-0 relative group">
              <div className={`
                w-10 h-10 rounded-full flex items-center justify-center
                ${notifier.last_notification_success === true ? 'bg-green-900/30 text-green-400' : 
                  notifier.last_notification_success === false ? 'bg-red-900/30 text-red-400' : 
                  'bg-green-900/30 text-green-400'}
              `}>
                {notifier.last_notification_success === false ? (
                  <svg className="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                  </svg>
                ) : (
                  <svg className="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                  </svg>
                )}
              </div>
              {/* Tooltip */}
              <div className="absolute left-1/2 -translate-x-1/2 bottom-full mb-2 px-3 py-1.5 bg-gray-800 text-white text-xs rounded-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-10 shadow-lg">
                {notifier.last_notification_success === false 
                  ? 'Last notification failed' 
                  : 'Notifier online'}
              </div>
            </div>

            {/* Main Info */}
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2 mb-1">
                <h3 className="text-lg font-semibold text-white truncate">
                  {notifier.name}
                </h3>
                <span className="px-2 py-0.5 rounded-full bg-gray-700/50 text-xs text-gray-300 border border-gray-500/30">
                  {notifier.type}
                </span>
              </div>
              
              <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm text-gray-400">
                <div className="flex items-center gap-1">
                  <span className="text-gray-500">ID:</span>
                  <span className="font-mono text-xs bg-gray-800 px-1.5 py-0.5 rounded select-all" onClick={e => e.stopPropagation()}>
                    {notifier.id}
                  </span>
                </div>
                
                <div className="flex items-center gap-1">
                  <span className="text-gray-500">Owner:</span>
                  <span className="text-gray-300">{notifier.owner || 'System'}</span>
                </div>

                <div className="flex items-center gap-1">
                  <span className="text-gray-500">Last Update:</span>
                  <span className={notifier.last_notification_success === false ? 'text-red-400' : 'text-gray-300'}>
                    {formatTimeAgo(notifier.last_notification_at)}
                  </span>
                </div>
              </div>
            </div>

            {/* Scrapers List */}
            <div className="flex-shrink-0 w-full md:w-48">
              <p className="text-xs text-gray-500 mb-1">Monitoring {notifier.vendor_ids.length} vendors</p>
              <div className="flex flex-wrap gap-1">
                {(expandedVendorIds.has(notifier.id) ? notifier.vendor_ids : notifier.vendor_ids.slice(0, 3)).map(vid => (
                  <span key={vid} className="px-1.5 py-0.5 rounded bg-gray-800 text-xs text-gray-300 border border-gray-700">
                    {vendors[vid] || vid}
                  </span>
                ))}
                {!expandedVendorIds.has(notifier.id) && notifier.vendor_ids.length > 3 && (
                  <button
                    onClick={(e) => toggleExpandVendors(e, notifier.id)}
                    className="px-1.5 py-0.5 rounded bg-gray-800 text-xs text-gray-400 border border-gray-700 hover:bg-gray-700 transition-colors"
                  >
                    +{notifier.vendor_ids.length - 3}
                  </button>
                )}
                {expandedVendorIds.has(notifier.id) && notifier.vendor_ids.length > 3 && (
                  <button
                    onClick={(e) => toggleExpandVendors(e, notifier.id)}
                    className="px-1.5 py-0.5 rounded bg-gray-800 text-xs text-gray-400 border border-gray-700 hover:bg-gray-700 transition-colors"
                  >
                    Show less
                  </button>
                )}
              </div>
            </div>
          </div>
        </GlassCard>
      ))}
    </div>
  );
};
