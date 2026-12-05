'use client'

import { SETTINGS_TABS, type SettingsTabKey } from '../../lib/settingsIndex'

interface SettingsTabsProps {
  activeTab: SettingsTabKey
  onSelect: (tab: SettingsTabKey) => void
}

export default function SettingsTabs({ activeTab, onSelect }: SettingsTabsProps) {
  return (
    <div className="border-b border-mathua-border mb-6">
      <div
        role="tablist"
        aria-label="Settings sections"
        className="-mb-px flex gap-1 overflow-x-auto"
      >
        {SETTINGS_TABS.map((tab, index) => {
          const isActive = activeTab === tab.key
          return (
            <button
              key={tab.key}
              type="button"
              role="tab"
              id={`settings-tab-${tab.key}`}
              aria-selected={isActive}
              aria-controls={`settings-panel-${tab.key}`}
              onClick={() => onSelect(tab.key)}
              onKeyDown={(event) => {
                if (event.key === 'ArrowRight') {
                  event.preventDefault()
                  const next = SETTINGS_TABS[(index + 1) % SETTINGS_TABS.length]
                  onSelect(next.key)
                  document.getElementById(`settings-tab-${next.key}`)?.focus()
                } else if (event.key === 'ArrowLeft') {
                  event.preventDefault()
                  const prev = SETTINGS_TABS[(index - 1 + SETTINGS_TABS.length) % SETTINGS_TABS.length]
                  onSelect(prev.key)
                  document.getElementById(`settings-tab-${prev.key}`)?.focus()
                }
              }}
              className={`shrink-0 border-b-2 px-3 py-2.5 font-mono text-xs transition-colors whitespace-nowrap ${
                isActive
                  ? 'border-mathua-blue text-mathua-blue'
                  : 'border-transparent text-mathua-secondary hover:border-mathua-border hover:text-mathua-primary'
              }`}
            >
              {tab.label}
            </button>
          )
        })}
      </div>
    </div>
  )
}
