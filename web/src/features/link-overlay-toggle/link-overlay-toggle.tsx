import { Button } from '@/shared/ui'

interface LinkOverlayToggleProps {
  enabled: boolean
  onChange: (enabled: boolean) => void
}

export function LinkOverlayToggle({ enabled, onChange }: LinkOverlayToggleProps) {
  return (
    <Button compact variant={enabled ? 'primary' : 'secondary'} aria-pressed={enabled} onClick={() => onChange(!enabled)}>
      Link overlay
    </Button>
  )
}
