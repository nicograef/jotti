import { useQuery, useQueryClient } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import type { QueryResult } from '@/lib/queryClient'

import {
  DruckstationBackend,
  type DruckstationConfig,
  type FehlgeschlagenerDruckauftrag,
  type Kategorie,
} from './DruckstationBackend'
import {
  type ProduktAuswahl,
  type Zusatzdrucker,
  ZusatzdruckerBackend,
  type ZusatzdruckerUebersicht,
} from './ZusatzdruckerBackend'

const druckstationBackend = new DruckstationBackend(BackendSingleton)
const zusatzdruckerBackend = new ZusatzdruckerBackend(BackendSingleton)

async function druckstationTestbonDrucken(kategorie: Kategorie) {
  await druckstationBackend.testbonDrucken(kategorie)
}

async function zusatzdruckerTestbonDrucken(id: number) {
  await zusatzdruckerBackend.testbonDrucken(id)
}

const DRUCKSTATIONEN_KEY = 'druckstationen'
const FEHLGESCHLAGENE_DRUCKAUFTRAEGE_KEY = 'fehlgeschlagene-druckauftraege'
const ZUSATZDRUCKER_KEY = 'zusatzdrucker'

interface DruckstationenResult extends QueryResult<DruckstationConfig[]> {
  druckstationen: DruckstationConfig[]
  updateDruckstation: (newConfig: DruckstationConfig) => Promise<void>
  testbonDrucken: (kategorie: Kategorie) => Promise<void>
}

export function useDruckstationen(): DruckstationenResult {
  const queryClient = useQueryClient()
  const {
    isPending,
    isLoadingError,
    data = [],
    refetch,
  } = useQuery({
    queryKey: [DRUCKSTATIONEN_KEY],
    queryFn: () => druckstationBackend.getDruckstationen(),
  })

  const updateDruckstation = async (newConfig: DruckstationConfig) => {
    await druckstationBackend.updateDruckstation(newConfig)
    // Scheitert das Nachladen, darf die nächste Speicherung nicht den alten Stand senden.
    queryClient.setQueryData<DruckstationConfig[]>(
      [DRUCKSTATIONEN_KEY],
      (alt) =>
        alt?.map((d) => (d.kategorie === newConfig.kategorie ? newConfig : d)),
    )
    await queryClient.invalidateQueries({ queryKey: [DRUCKSTATIONEN_KEY] })
  }

  return {
    druckstationen: data,
    isPending,
    isLoadingError,
    refetch,
    updateDruckstation,
    testbonDrucken: druckstationTestbonDrucken,
  }
}

// druckerEingerichtet is undefined while a printer list is missing: an unknown state is not "no printer".
export function useDruckerEingerichtet(): {
  druckerEingerichtet: boolean | undefined
  isPending: boolean
} {
  const stationen = useDruckstationen()
  const zusatz = useZusatzdrucker()
  const gefunden = [...stationen.druckstationen, ...zusatz.zusatzdrucker].some(
    (drucker) => drucker.druckerIp !== '',
  )
  const isPending = stationen.isPending || zusatz.isPending
  const unbekannt =
    isPending || stationen.isLoadingError || zusatz.isLoadingError
  return {
    druckerEingerichtet: gefunden || (unbekannt ? undefined : false),
    isPending,
  }
}

interface FehlgeschlageneDruckauftraegeResult {
  druckauftraege: FehlgeschlagenerDruckauftrag[]
  erneutVersuchen: (id: number) => Promise<void>
  verwerfen: (id: number) => Promise<void>
  alleVerwerfen: () => Promise<number>
}

export function useFehlgeschlageneDruckauftraege(): FehlgeschlageneDruckauftraegeResult {
  const queryClient = useQueryClient()
  const { data = [] } = useQuery({
    queryKey: [FEHLGESCHLAGENE_DRUCKAUFTRAEGE_KEY],
    queryFn: () => druckstationBackend.getFehlgeschlageneDruckauftraege(),
  })

  const erneutVersuchen = async (id: number) => {
    await druckstationBackend.druckauftragErneutVersuchen(id)
    await queryClient.invalidateQueries({
      queryKey: [FEHLGESCHLAGENE_DRUCKAUFTRAEGE_KEY],
    })
  }

  const verwerfen = async (id: number) => {
    await druckstationBackend.druckauftragVerwerfen(id)
    await queryClient.invalidateQueries({
      queryKey: [FEHLGESCHLAGENE_DRUCKAUFTRAEGE_KEY],
    })
  }

  const alleVerwerfen = async () => {
    const verworfen = await druckstationBackend.druckauftraegeVerwerfen()
    await queryClient.invalidateQueries({
      queryKey: [FEHLGESCHLAGENE_DRUCKAUFTRAEGE_KEY],
    })
    return verworfen
  }

  return {
    druckauftraege: data,
    erneutVersuchen,
    verwerfen,
    alleVerwerfen,
  }
}

interface ZusatzdruckerResult extends QueryResult<ZusatzdruckerUebersicht> {
  zusatzdrucker: Zusatzdrucker[]
  produktAuswahl: ProduktAuswahl[]
  anlegen: (name: string) => Promise<void>
  aendern: (zusatzdrucker: Zusatzdrucker) => Promise<void>
  loeschen: (id: number) => Promise<void>
  testbonDrucken: (id: number) => Promise<void>
  produktZuordnen: (produktId: number, zusatzdruckerId: number) => Promise<void>
  zuordnungEntfernen: (produktId: number) => Promise<void>
}

export function useZusatzdrucker(): ZusatzdruckerResult {
  const queryClient = useQueryClient()
  const { isPending, isLoadingError, data, refetch } = useQuery({
    queryKey: [ZUSATZDRUCKER_KEY],
    queryFn: () => zusatzdruckerBackend.getZusatzdrucker(),
  })

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: [ZUSATZDRUCKER_KEY] })

  const anlegen = async (name: string) => {
    await zusatzdruckerBackend.anlegen(name)
    await invalidate()
  }

  const aendern = async (zusatzdrucker: Zusatzdrucker) => {
    await zusatzdruckerBackend.aendern(zusatzdrucker)
    // Wie bei den Druckstationen: der gespeicherte Stand gilt auch ohne Nachladen.
    queryClient.setQueryData<ZusatzdruckerUebersicht>(
      [ZUSATZDRUCKER_KEY],
      (alt) =>
        alt && {
          ...alt,
          zusatzdrucker: alt.zusatzdrucker.map((zd) =>
            zd.id === zusatzdrucker.id ? zusatzdrucker : zd,
          ),
        },
    )
    await invalidate()
  }

  const loeschen = async (id: number) => {
    await zusatzdruckerBackend.loeschen(id)
    await invalidate()
  }

  const produktZuordnen = async (
    produktId: number,
    zusatzdruckerId: number,
  ) => {
    await zusatzdruckerBackend.produktZuordnen(produktId, zusatzdruckerId)
    await invalidate()
  }

  const zuordnungEntfernen = async (produktId: number) => {
    await zusatzdruckerBackend.zuordnungEntfernen(produktId)
    await invalidate()
  }

  return {
    zusatzdrucker: data?.zusatzdrucker ?? [],
    produktAuswahl: data?.produktAuswahl ?? [],
    isPending,
    isLoadingError,
    refetch,
    anlegen,
    aendern,
    loeschen,
    testbonDrucken: zusatzdruckerTestbonDrucken,
    produktZuordnen,
    zuordnungEntfernen,
  }
}
