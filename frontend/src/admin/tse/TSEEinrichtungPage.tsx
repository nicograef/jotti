import { AdminPageHeader } from '@/admin/components/AdminPageHeader'
import { Button } from '@/components/ui/button'

import { TSEEinrichtungWizard } from './TSEEinrichtungWizard'
import { TSEKonfigurationSection } from './TSEKonfigurationSection'

const LEITFADEN_URL = 'https://jotti.rocks/docs/leitfaden/tse-einrichten/'

export function TSEEinrichtungPage() {
  return (
    <div className="flex flex-col gap-6 max-w-2xl">
      <div className="print:hidden">
        <AdminPageHeader
          titel="TSE einrichten"
          aktionen={
            <Button variant="outline" size="sm" asChild>
              <a href={LEITFADEN_URL} target="_blank" rel="noopener noreferrer">
                Anleitung öffnen
              </a>
            </Button>
          }
        />
      </div>
      <TSEEinrichtungWizard>
        <TSEKonfigurationSection />
      </TSEEinrichtungWizard>
    </div>
  )
}
