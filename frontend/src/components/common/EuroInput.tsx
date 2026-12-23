import { Input } from '@/components/ui/input'
import { cn, formatCents, parseCentsOderNull } from '@/lib/utils'

/**
 * Keeps digits, dots and one comma. Dots stay as typed: only `parseCentsOderNull` sees enough of the
 * amount to tell `4.5` from `1.290`, and a dot after the comma (`1,290.00`) must stay invalid.
 */
const cleanInput = (input: string): string => {
  const [ganze = '', ...rest] = input.replace(/[^0-9.,]/g, '').split(',')
  if (rest.length === 0) return ganze
  const cents = rest.join('')
  return ganze + ',' + (cents.includes('.') ? cents : cents.slice(0, 2))
}

const formatBlur = (raw: string): string => {
  const cents = parseCentsOderNull(raw)
  return cents === null ? '' : formatCents(cents)
}

interface EuroInputProps {
  value: string
  /** Receives the sanitised string on every change and the canonical string on blur. */
  onValueChange: (value: string) => void
  onBlur?: () => void
  id?: string
  placeholder?: string | undefined
  className?: string | undefined
  'aria-invalid'?: boolean
}

/** String in, string out — wrap it in a form field for cents-based state. */
export function EuroInput({
  value,
  onValueChange,
  onBlur,
  id,
  placeholder = '0,00',
  className,
  'aria-invalid': ariaInvalid,
}: EuroInputProps) {
  return (
    <div className="relative">
      <span className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-2.5 text-sm text-muted-foreground">
        €
      </span>
      <Input
        id={id}
        type="text"
        inputMode="decimal"
        className={cn('pl-7', className)}
        autoComplete="off"
        spellCheck={false}
        placeholder={placeholder}
        aria-invalid={ariaInvalid}
        value={value}
        onChange={(e) => {
          onValueChange(cleanInput(e.target.value))
        }}
        onBlur={() => {
          onValueChange(formatBlur(value))
          onBlur?.()
        }}
      />
    </div>
  )
}
