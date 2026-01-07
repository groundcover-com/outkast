import React from 'react';

interface GlassCardProps {
  children: React.ReactNode;
  className?: string;
  hover?: boolean;
  onClick?: () => void;
}

export const GlassCard: React.FC<GlassCardProps> = ({
  children,
  className = '',
  hover = false,
  onClick,
}) => {
  const baseClasses = hover ? 'glass-hover cursor-pointer' : 'glass';
  
  return (
    <div
      className={`${baseClasses} p-6 shadow-glass ${className}`}
      onClick={onClick}
    >
      {children}
    </div>
  );
};

