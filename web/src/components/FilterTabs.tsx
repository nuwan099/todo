import type { FilterValue } from '../types';

interface FilterTabsProps {
  active: FilterValue;
  onChange: (filter: FilterValue) => void;
}

const TABS: { label: string; value: FilterValue }[] = [
  { label: 'Incomplete', value: 'incomplete' },
  { label: 'All', value: 'all' },
  { label: 'Completed', value: 'completed' },
  { label: 'Overdue', value: 'overdue' },
];

export default function FilterTabs({ active, onChange }: FilterTabsProps) {
  return (
    <div role="tablist" aria-label="Task filters" className="flex gap-1 border-b border-gray-200 mb-4">
      {TABS.map((tab) => {
        const isActive = active === tab.value;
        return (
          <button
            key={tab.value}
            role="tab"
            aria-selected={isActive}
            onClick={() => onChange(tab.value)}
            className={[
              'px-4 py-2 text-sm font-medium rounded-t focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500',
              isActive
                ? 'bg-white border border-b-white border-gray-200 -mb-px text-blue-600'
                : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50',
            ].join(' ')}
          >
            {tab.label}
          </button>
        );
      })}
    </div>
  );
}
