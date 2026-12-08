import { useEffect, useRef, useState } from 'react';
import type { CSSProperties } from 'react';
import type { MapModel } from '../game/types';
import type { Layer, MapEngine, MapView } from '../game/map/types';

interface Props {
  model: MapModel;
  placeName: string;
  selectedPlace: string | null;
  onSelectPlace: (id: string) => void;
  changedZoneIds: Set<string>;
}

export function MapPanel({ model, placeName, selectedPlace, onSelectPlace, changedZoneIds }: Props) {
  const sceneHost = useRef<HTMLDivElement | null>(null);
  const engine = useRef<MapEngine | null>(null);
  const [layer, setLayer] = useState<Layer>('situation');
  const [mapError, setMapError] = useState(false);
  const latestView = useRef<MapView>({ model, layer, selectedPlace, placeName, changedZoneIds });
  const selectPlace = useRef(onSelectPlace);

  useEffect(() => {
    latestView.current = { model, layer, selectedPlace, placeName, changedZoneIds };
    selectPlace.current = onSelectPlace;
    engine.current?.setView(latestView.current);
  }, [model, layer, selectedPlace, placeName, changedZoneIds, onSelectPlace]);

  useEffect(() => {
    const host = sceneHost.current;
    if (!host) return;
    let active = true;

    // Phaser is only loaded once the player reaches the map.
    void import('../game/map/engine').then(({ createMapEngine }) => {
      if (!active) return;
      engine.current = createMapEngine(host, latestView.current, (id) => selectPlace.current(id));
    }).catch((error: unknown) => {
      if (!active) return;
      console.error('驻地地图引擎启动失败', error);
      setMapError(true);
    });

    return () => {
      active = false;
      engine.current?.destroy();
      engine.current = null;
    };
  }, []);

  const legend =
    layer === 'situation'
      ? [
          { cls: 'warn', label: '有告急局势' },
          { cls: 'flat', label: '按部就班' },
          { cls: 'sel', label: '当前地点' },
          ...(changedZoneIds.size > 0 ? [{ cls: 'changed', label: '本月有变化' }] : []),
        ]
      : layer === 'intel'
        ? [
            { cls: 'intel', label: '有已知线索' },
            { cls: 'flat', label: '尚无材料' },
          ]
        : [
            { cls: 'mint', label: '关系为正' },
            { cls: 'orange', label: '关系为负' },
            { cls: 'flat', label: '线宽 = 强度' },
          ];

  return (
    <section className="map-panel" aria-label="驻地地图">
      <div className="map-head">
        <div>
          <span className="eyebrow">纵剖面 / SECTION A–A</span>
          <h1>驻地态势</h1>
          <p>{placeName} · 点击地点查看当地局势与行动</p>
        </div>
        <div className="layers" role="group" aria-label="地图图层">
          {([
            ['situation', '态势'],
            ['intel', '情报'],
            ['relations', '部门关系'],
          ] as [Layer, string][]).map(([key, label]) => (
            <button
              key={key}
              className={`layer-btn ${layer === key ? 'on' : ''}`}
              aria-pressed={layer === key}
              data-layer={key}
              onClick={() => setLayer(key)}
            >
              {label}
            </button>
          ))}
        </div>
      </div>
      <div className="map-view">
        <div className="blueprint">
          <div className="map-scene" ref={sceneHost} aria-hidden="true" />
          {mapError && <p className="map-error" role="status">地图画面加载失败，可点击地点按钮查看详情。</p>}
          {model.zones.map((zone) => {
            const urgent = layer === 'situation' && zone.tone === 'warn';
            const signal = layer === 'intel' && zone.hasIntel;
            const sel = selectedPlace === zone.id;
            const changed = changedZoneIds.has(zone.id);
            return (
              <button
                key={zone.id}
                className={`marker ${urgent ? 'urgent' : ''} ${signal ? 'signal' : ''} ${sel ? 'selected' : ''} ${changed ? 'changed' : ''}`}
                style={{ '--x': `${zone.x}%`, '--y': `${zone.y}%` } as CSSProperties}
                aria-pressed={sel}
                title={`${zone.name} · ${zone.statusLabel}${changed ? ' · 本月有变化' : ''}`}
                data-testid={`map-marker-${zone.id}`}
                onClick={() => onSelectPlace(zone.id)}
              >
                <i />
                <b>{zone.name}</b>
                <small>{urgent ? '!' : signal ? '·' : ''}</small>
              </button>
            );
          })}
        </div>
      </div>
      <div className="map-key" aria-label="图例">
        {legend.map((item) => (
          <span key={item.label} className={`key-item ${item.cls}`}>
            <i />
            {item.label}
          </span>
        ))}
      </div>
    </section>
  );
}
