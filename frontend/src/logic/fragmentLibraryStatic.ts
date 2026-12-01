// 碎片内容库的只读快照，用于浏览器联调模式。
//
// 生产环境通过 Wails 绑定 GetFragmentLibrary/GetAllFragments 读取同一份
// events/fragments.json；浏览器联调走调试 HTTP 时没有这两个端点，这里用
// 构建期打包的同一份内容补齐标题与「未核实传闻」列表。只读展示，不参与判定。

import raw from '../../../events/fragments.json';

export interface StaticFragmentMeta {
  id: string;
  title: string;
  department?: string;
  body_template?: string;
}

const list = ((raw as unknown as { fragments?: StaticFragmentMeta[] }).fragments || []).filter(
  (f) => Boolean(f && f.id),
);

export const STATIC_FRAGMENT_LIBRARY: StaticFragmentMeta[] = list;
export const STATIC_FRAGMENT_IDS: string[] = list.map((f) => f.id);
