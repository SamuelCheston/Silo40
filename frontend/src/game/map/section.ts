import Phaser from 'phaser';
import type { MapZone } from '../types';
import { BAND_HEIGHT, bandY } from './layout';
import type { MapView } from './types';

const SHAFT = 433;
const LABEL_FONT = '"Noto Sans CJK SC", sans-serif';

export interface Band {
  zone: MapZone;
  left: number;
  right: number;
  y: number;
}

export function buildBands(zones: MapZone[]): Band[] {
  return zones.filter((zone) => zone.id !== 'surface').map((zone, i) => ({
    zone,
    left: 253 + (((i * 37) % 41) - 20),
    right: 621 - (((i * 23) % 41) - 20),
    y: bandY(i),
  }));
}

function rgb(color: string) {
  return Number.parseInt(color.slice(1, 7), 16);
}

function alpha(color: string) {
  return color.length === 9 ? Number.parseInt(color.slice(7), 16) / 255 : 1;
}

function brushes(graphics: Phaser.GameObjects.Graphics) {
  const path = (points: number[][], fill: string | null, stroke: string | null, width = 1) => {
    const vertices = points.map(([x, y]) => new Phaser.Math.Vector2(x, y));
    if (fill) graphics.fillStyle(rgb(fill), alpha(fill)).fillPoints(vertices, true);
    if (stroke) graphics.lineStyle(width, rgb(stroke), alpha(stroke)).strokePoints(vertices, Boolean(fill));
  };
  const rect = (x: number, y: number, w: number, h: number, fill: string | null, stroke?: string) => {
    if (fill) graphics.fillStyle(rgb(fill), alpha(fill)).fillRect(x, y, w, h);
    if (stroke) graphics.lineStyle(1, rgb(stroke), alpha(stroke)).strokeRect(x, y, w, h);
  };
  const circle = (x: number, y: number, radius: number, fill: string, stroke?: string, width = 1) => {
    graphics.fillStyle(rgb(fill), alpha(fill)).fillCircle(x, y, radius);
    if (stroke) graphics.lineStyle(width, rgb(stroke), alpha(stroke)).strokeCircle(x, y, radius);
  };
  return { path, rect, circle };
}

export function drawRock(graphics: Phaser.GameObjects.Graphics) {
  const { path, rect } = brushes(graphics);
  for (let xx = 98; xx < 819; xx += 36) path([[xx, 64], [xx, 563]], null, '#41433845');
  for (let yy = 86; yy < 559; yy += 28) path([[98, yy], [818, yy]], null, '#41433845');
  const random = new Phaser.Math.RandomDataGenerator(['silo-rock']);
  for (let i = 0; i < 29; i++) {
    for (const side of [-1, 1]) {
      const y = 76 + i * 17;
      const x = SHAFT + side * (205 + random.frac() * 112);
      const length = 30 + random.frac() * 95;
      path(
        [[x, y], [x + side * length * 0.29, y - 9 - random.frac() * 12],
          [x + side * length * 0.69, y + random.frac() * 10], [x + side * length, y - 6]],
        null,
        i % 5 ? '#6063543f' : '#8f8b615a',
      );
    }
  }
  for (let i = 0; i < 1800; i++) {
    const x = 70 + random.frac() * 760;
    const y = 62 + random.frac() * 492;
    if (Math.abs(x - SHAFT) < 110) continue;
    rect(x, y, random.frac() > 0.93 ? 4 : 1, 1, random.frac() > 0.7 ? '#a3a58b32' : '#848b7334');
  }
}

export function drawSection(
  graphics: Phaser.GameObjects.Graphics,
  labels: Phaser.GameObjects.Container,
  bands: Band[],
  { model, layer, selectedPlace, placeName, changedZoneIds }: MapView,
) {
  const { path, rect, circle } = brushes(graphics);
  const text = (value: string, x: number, y: number, color = '#a6a390', size = 11, fontFamily = 'monospace') => {
    const label = graphics.scene.add.text(x, y + 2, value, { color, fontSize: size, fontFamily });
    labels.add(label.setOrigin(0, 1).setResolution(2));
  };
  const lamp = (x: number, y: number, color = '#dfc383') => {
    for (const radius of [24, 18, 12, 6]) {
      graphics.fillStyle(rgb(color), 0.09).fillCircle(x, y, radius);
    }
    rect(x - 4, y - 1, 8, 2, color);
  };
  const windowPane = (x: number, y: number, w: number, h: number, color: string) => {
    rect(x, y, w, h, color, '#6a6753');
    path([[x + w / 2, y], [x + w / 2, y + h]], null, '#494b3e');
    path([[x, y + h / 2], [x + w, y + h / 2]], null, '#494b3e');
  };
  // 房间陈设按 mock 的 56 高坐标绘制，再纵向压缩到 34 高的动态 band。
  const roomFits = (band: Band) => {
    const { left, right, zone } = band;
    const s = '#6a7060';
    const type = zone.room;
    graphics.save();
    graphics.translateCanvas(0, band.y);
    graphics.scaleCanvas(1, BAND_HEIGHT / 56);
    const y = 0;
    if (type === 'court') {
      for (let x = left + 24; x < right - 15; x += 52) windowPane(x, y + 13, 24, 22, '#3d4032');
      for (const x of [left + 68, right - 59]) {
        rect(x, y + 36, 42, 6, '#6a5c46');
        rect(x + 4, y + 42, 3, 13, '#716854');
        rect(x + 35, y + 42, 3, 13, '#716854');
      }
    } else if (type === 'servers') {
      for (let x = left + 15; x < right - 28; x += 31) {
        if (Math.abs(x - SHAFT) < 32) continue;
        rect(x, y + 12, 19, 42, '#242d2a', s);
        for (let yy = y + 18; yy < y + 49; yy += 5) {
          rect(x + 4, yy, 10, 1, '#626c63');
          rect(x + 15, yy, 1, 1, yy % 3 ? '#71ac91' : '#d4aa66');
        }
      }
    } else if (type === 'housing') {
      for (let x = left + 13; x < right - 34; x += 44) {
        rect(x - 4, y + 7, 39, 47, '#34372e', '#555849');
        windowPane(x, y + 15, 17, 17, x % 3 ? '#776647' : '#4b574b');
        rect(x + 21, y + 27, 9, 27, '#2a2b23', '#60604d');
        rect(x + 25, y + 40, 1, 1, '#c0a071');
      }
    } else if (type === 'grow') {
      for (let x = left + 14; x < right - 30; x += 36) {
        lamp(x + 11, y + 15, '#88b89a');
        rect(x, y + 44, 26, 9, '#455b43', '#667a5b');
        for (let i = 0; i < 4; i++) {
          const xx = x + 4 + i * 5;
          path([[xx, y + 45], [xx + 1, y + 31 - (i % 2) * 4], [xx + 3, y + 37]], null, '#859361');
          path([[xx, y + 40], [xx - 2, y + 36]], null, '#6b8d66');
        }
      }
    } else if (type === 'water') {
      const wet = zone.tone !== 'warn' ? '#91a995' : '#bc7c5a';
      path([[left + 16, y + 18], [right - 21, y + 18], [right - 21, y + 46]], null, '#1c211b', 9);
      path([[left + 16, y + 18], [right - 21, y + 18], [right - 21, y + 46]], null, wet, 4);
      [left + 50, left + 116, right - 74].forEach((x) => {
        path([[x, y + 18], [x, y + 33]], null, wet, 4);
        rect(x - 16, y + 43, 32, 9, '#485349', s);
        circle(x, y + 38, 12, '#37483d', wet, 2);
        circle(x, y + 38, 4, wet);
      });
      if (zone.tone === 'warn') {
        path([[right - 25, y + 17], [right - 20, y + 20], [right - 26, y + 23]], null, '#ffad75', 2);
        path([[right - 25, y + 28], [right - 27, y + 35], [right - 31, y + 43]], null, '#a4bdaf');
        circle(right - 32, y + 46, 2, '#a4bdaf');
      }
    } else {
      path([[left + 18, y + 54], [right - 11, y + 54]], null, '#84816d', 2);
      for (let x = left + 20; x < right - 32; x += 53) {
        path([[x - 8, y + 55], [x + 7, y + 12], [x + 40, y + 12], [x + 48, y + 55]], null, '#6a6352', 3);
      }
      path([[left + 27, y + 34], [left + 63, y + 34], [left + 58, y + 46], [left + 34, y + 46]], '#6f6652', '#918570');
      circle(left + 37, y + 50, 3, '#b2a17c');
      circle(left + 55, y + 50, 3, '#b2a17c');
    }
    graphics.restore();
  };
  // 地表
  path([[109, 91], [251, 91], [277, 82], [369, 82], [391, 88], [468, 88],
    [503, 77], [597, 77], [625, 91], [792, 91]], null, '#83816c', 2);
  path([[402, 86], [402, 72], [413, 64], [454, 64], [466, 72], [466, 86]], '#42483b', '#8d8f74');
  for (let x = 409; x < 462; x += 8) path([[x, 70], [x, 85]], null, '#666e57');
  text('SECTION A–A', 109, 76, '#afa68e', 12);
  text('SURFACE', 725, 76, '#8e9783');

  const last = bands[bands.length - 1];
  const shaftBottom = last ? last.y + BAND_HEIGHT + 14 : 548;
  if (bands.length > 0) {
    const start = bands[0];
    const first = [start.left - 12, start.y - 6];
    const body = [
      first,
      ...bands.flatMap((f, index) =>
        index === 0
          ? [[f.left - 12, f.y + 37]]
          : [[f.left - 12, f.y - 6], [f.left - 12, f.y + 37]],
      ),
      [last.left + 12, last.y + 50], [last.right - 12, last.y + 50],
      ...[...bands].reverse().flatMap((f) => [[f.right + 11, f.y + 37], [f.right + 11, f.y - 6]]),
      first,
    ];
    path(body, '#252a23', '#727a67', 2);
  }

  bands.forEach((band) => {
    const { left, right, y, zone } = band;
    const sel = selectedPlace === zone.id;
    const warning = zone.tone === 'warn' && layer === 'situation';
    const highlight = layer === 'intel' && zone.hasIntel;
    const line = warning ? '#d28a5a' : highlight ? '#a5c09e' : sel ? '#edbd72' : '#677463';
    const ground = warning ? '#624332' : highlight ? '#465746' : '#3e4739';
    if (graphics.scene.game.renderer.type === Phaser.WEBGL) {
      graphics.fillGradientStyle(0x353c31, 0x353c31, rgb(ground), rgb(ground)).fillRect(left, y, right - left, BAND_HEIGHT);
      rect(left, y, right - left, BAND_HEIGHT, null, line);
    } else {
      rect(left, y, right - left, BAND_HEIGHT, ground, line);
    }
    rect(left - 3, y - 3, right - left + 6, 4, '#697265');
    rect(left - 3, y + BAND_HEIGHT - 2, right - left + 6, 4, line);
    for (let x = left + 8; x < right; x += 14) rect(x, y + BAND_HEIGHT, 3, 1, '#262b23');
    roomFits(band);
    lamp(left + 18, y + 5, warning ? '#ffc080' : '#baac7c');
    lamp(right - 17, y + 5, warning ? '#ff9759' : '#baac7c');
    path([[143, y + 17], [left - 15, y + 17]], null, sel ? line : '#565c4e');
    circle(left - 15, y + 17, 2, line);
    text(zone.floorLabel, 104, y + 13, sel ? line : '#a49e89', 10);
    text(zone.name, 104, y + 27, sel ? '#eee2c7' : '#b2af9b', 11, LABEL_FONT);
    // 换月高亮：所有图层都画，金色虚线框 + 右侧标注。
    if (changedZoneIds.has(zone.id)) {
      const outline = new Phaser.Geom.Rectangle(left - 5, y - 5, right - left + 10, BAND_HEIGHT + 10);
      graphics.lineStyle(1, 0xedbd72);
      for (const edge of [outline.getLineA(), outline.getLineB(), outline.getLineC(), outline.getLineD()]) {
        const length = Phaser.Geom.Line.Length(edge);
        for (let start = 0; start < length; start += 8) {
          const from = edge.getPoint(start / length);
          const to = edge.getPoint(Math.min(start + 5, length) / length);
          graphics.lineBetween(from.x, from.y, to.x, to.y);
        }
      }
      text('本月有变化', right + 16, y + 21, '#edbd72', 10, LABEL_FONT);
    }
  });

  // 竖井与楼梯
  rect(SHAFT - 20, 95, 40, shaftBottom - 95, '#282e27', '#9aa087');
  rect(SHAFT - 20, 95, 3, shaftBottom - 95, '#858b73');
  rect(SHAFT + 18, 95, 3, shaftBottom - 95, '#858b73');
  path([[SHAFT - 4, 98], [SHAFT - 4, shaftBottom - 4]], null, '#686e5a');
  path([[SHAFT + 3, 98], [SHAFT + 3, shaftBottom - 4]], null, '#686e5a');
  for (let y = 105, i = 0; y < shaftBottom - 25; y += 22, i++) {
    const start = SHAFT + (i % 2 ? 14 : -14);
    const end = SHAFT - (i % 2 ? 14 : -14);
    path([[start, y], [end, y + 17]], null, '#919578', 1.4);
    for (let j = 0; j < 6; j++) {
      const x = start + ((end - start) * j) / 6;
      const stair = y + (j * 17) / 6;
      path([[x - 2, stair], [x + 3, stair]], null, '#a6a78b');
    }
  }
  bands.forEach(({ y }) => {
    rect(SHAFT - 18, y + BAND_HEIGHT - 3, 36, 4, '#9b9f83');
    rect(SHAFT - 9, y + 4, 18, 3, '#9b9270');
  });

  // 深度标尺
  path([[143, 102], [143, 541]], null, '#565c4e');
  path([[748, 108], [748, 541]], null, '#565c4e');
  for (let y = 112; y < 547; y += 12) path([[748, y], [755 + (y % 60 === 52 ? 7 : 0), y]], null, '#697360');
  if (last) text(`${last.zone.maxLevel}F`, 759, 548, '#a39d86');
  path([[108, 568], [792, 568]], null, '#575d4f');
  text('SECTION A–A', 109, 588, '#908f7c', 11);
  text(placeName, 735, 588, '#908f7c', 11, LABEL_FONT);

  // 部门关系层：贝塞尔连线，正=mint / 负=orange，线宽随强度
  if (layer === 'relations') {
    const bandByDept = new Map<string, Band>();
    for (const band of bands) {
      for (const d of band.zone.departments) if (!bandByDept.has(d)) bandByDept.set(d, band);
    }
    for (const rel of model.relations) {
      const a = bandByDept.get(rel.from);
      const b = bandByDept.get(rel.to);
      if (!a || !b) continue;
      const x1 = (a.left + a.right) / 2;
      const y1 = a.y + BAND_HEIGHT / 2;
      const x2 = (b.left + b.right) / 2;
      const y2 = b.y + BAND_HEIGHT / 2;
      const bow = 100 + Math.abs(rel.value) * 60;
      const color = rel.value > 0 ? '#a7c6aacc' : '#ff986ccc';
      const curve = new Phaser.Curves.CubicBezier(
        new Phaser.Math.Vector2(x1, y1), new Phaser.Math.Vector2(x1 + bow, y1),
        new Phaser.Math.Vector2(x2 + bow, y2), new Phaser.Math.Vector2(x2, y2),
      );
      graphics.lineStyle(1 + Math.min(3, Math.abs(rel.value) * 3), rgb(color), alpha(color));
      graphics.strokePoints(curve.getPoints(32));
      circle(x1, y1, 3, color);
      circle(x2, y2, 3, color);
    }
  }
}
