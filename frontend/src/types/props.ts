export interface ProgressBarProps {
  percentage: number;
  max?: number;
  label?: string;
  showPercentage?: boolean;
  color?: 'blue' | 'emerald' | 'amber' | 'rose';
  size?: 'sm' | 'md' | 'lg';
}
