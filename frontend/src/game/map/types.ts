import type { MapModel } from '../types';

export type Layer = 'situation' | 'intel' | 'relations';

export interface MapView {
  model: MapModel;
  layer: Layer;
  selectedPlace: string | null;
  placeName: string;
  changedZoneIds: ReadonlySet<string>;
}

export interface MapEngine {
  setView(view: MapView): void;
  destroy(): void;
}
