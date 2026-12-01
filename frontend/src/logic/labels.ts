// 玩家可见的部门名统一中文；引擎内部仍使用英文 name 作为稳定标识。
const PROFESSION_LABELS: Record<string, string> = {
    Mayor: "市长办公室",
    Judicial: "司法部",
    IT: "IT 部",
    Police: "警察局",
    Medical: "医疗部",
    Supply: "补给部",
    Mechanical: "机械部",
    Mines: "矿业部",
    Agricultural: "农业部",
};

export function professionLabel(name?: string | null): string {
    if (!name) return "";
    return PROFESSION_LABELS[name] || name;
}

// 事件历史里的分类来自引擎枚举（crisis / player_action …），列表里不该出现英文。
const CATEGORY_LABELS: Record<string, string> = {
    player_action: "你的行动",
    crisis: "危机",
    special: "特殊事件",
    history: "历史",
    SOCIAL: "社会",
    EXTERNAL: "外部",
    storage_medium: "存储介质",
    prohibition: "禁令",
    old_book: "旧书",
};

export function categoryLabel(category?: string | null): string {
    if (!category) return "";
    return CATEGORY_LABELS[category] || CATEGORY_LABELS[String(category).toLowerCase()] || category;
}
