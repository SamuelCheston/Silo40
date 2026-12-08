import Phaser from 'phaser';
import { BAND_HEIGHT, MAP_HEIGHT, MAP_WIDTH } from './layout';
import { buildBands, drawRock, drawSection } from './section';
import type { MapEngine, MapView } from './types';

const RESOLUTION = 2;
const FRAME_WIDTH = MAP_WIDTH * RESOLUTION;
const FRAME_HEIGHT = MAP_HEIGHT * RESOLUTION;

class SiloMapScene extends Phaser.Scene {
  private rock!: Phaser.GameObjects.RenderTexture;
  private section!: Phaser.GameObjects.RenderTexture;
  private graphics!: Phaser.GameObjects.Graphics;
  private labels!: Phaser.GameObjects.Container;
  private hitAreas!: Phaser.GameObjects.Group;
  private dirty = true;
  private terrainDirty = true;

  constructor(private view: MapView, private readonly onSelectPlace: (id: string) => void) {
    super('silo-map');
  }

  create() {
    this.cameras.main.setOrigin(0, 0).setZoom(RESOLUTION);
    this.graphics = this.make.graphics({}, false);
    const renderer = this.game.renderer;
    const restore = () => {
      this.terrainDirty = true;
      this.dirty = true;
    };
    renderer.on(Phaser.Renderer.Events.RESTORE_WEBGL, restore);
    this.events.once(Phaser.Scenes.Events.SHUTDOWN, () => {
      renderer.off(Phaser.Renderer.Events.RESTORE_WEBGL, restore);
      this.graphics.destroy();
    });

    this.rock = this.add.renderTexture(0, 0, FRAME_WIDTH, FRAME_HEIGHT);
    this.rock.setOrigin(0).setScale(1 / RESOLUTION);

    const section = this.add.renderTexture(0, 0, FRAME_WIDTH, FRAME_HEIGHT);
    section.setOrigin(0).setScale(1 / RESOLUTION);
    this.section = section;
    this.labels = this.add.container();
    this.hitAreas = this.add.group();
  }

  setView(view: MapView) {
    this.view = view;
    this.dirty = true;
  }

  update() {
    if (!this.dirty) return;
    this.dirty = false;

    if (this.terrainDirty) {
      this.graphics.clear().scaleCanvas(RESOLUTION, RESOLUTION);
      drawRock(this.graphics);
      this.rock.clear().draw(this.graphics).render();
      this.terrainDirty = false;
    }

    const bands = buildBands(this.view.model.zones);
    this.graphics.clear().scaleCanvas(RESOLUTION, RESOLUTION);
    this.labels.removeAll(true);
    drawSection(this.graphics, this.labels, bands, this.view);
    this.section.clear().draw(this.graphics).render();

    this.hitAreas.clear(true, true);
    for (const { zone, left, right, y } of bands) {
      this.addHitArea(zone.id, left, y, right - left, BAND_HEIGHT);
    }
    if (this.view.model.zones.some((zone) => zone.id === 'surface')) {
      this.addHitArea('surface', 109, 61, 683, 32);
    }
  }

  private addHitArea(id: string, x: number, y: number, width: number, height: number) {
    const zone = this.add.zone(x, y, width, height).setOrigin(0).setInteractive({ useHandCursor: true });
    zone.on(Phaser.Input.Events.GAMEOBJECT_POINTER_UP, () => this.onSelectPlace(id));
    this.hitAreas.add(zone);
  }
}

export function createMapEngine(
  parent: HTMLElement,
  initialView: MapView,
  onSelectPlace: (id: string) => void,
): MapEngine {
  const scene = new SiloMapScene(initialView, onSelectPlace);
  const game = new Phaser.Game({
    type: Phaser.AUTO,
    parent,
    width: FRAME_WIDTH,
    height: FRAME_HEIGHT,
    transparent: true,
    scene,
    scale: { mode: Phaser.Scale.FIT, autoCenter: Phaser.Scale.CENTER_BOTH },
    fps: { limit: 30 },
    audio: { noAudio: true },
    input: { keyboard: false, gamepad: false },
    banner: false,
  });

  return {
    setView: (view) => scene.setView(view),
    destroy: () => game.destroy(true),
  };
}
