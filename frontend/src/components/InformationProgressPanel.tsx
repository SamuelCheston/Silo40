import { memo } from "react";
import { Box, Badge, Heading, HStack, Text, SimpleGrid } from "@chakra-ui/react";
import { useFragmentLibrary, fragmentTitle, fragmentTooltip } from "../logic/fragmentLibrary";

// 《共证》线进度面板 (修复3)：链节点点亮状态与部门事实覆盖。
// 数据全部来自后端权威快照 (information_progress)，前端不复算引擎公式。
// 线信息架构起，登记簿与 Q 是跨线共享事实，只在 LinesPanel 的共享事实带
// 说一次，本面板不再重复。

interface ChainNode {
    key: string;
    title: string;
    lit: boolean;
    count?: number;
}

interface PermeationProgress {
    fact_id: string;
    months_left: number;
    // 当前信念强度：低于地板会中断渗透、计数清零。
    belief: number;
}

interface DepartmentCoverage {
    name: string;
    above_floor: number;
    matured: number;
    permeating?: PermeationProgress[];
}

interface ResidentFactAcceptance {
    fact_id: string;
    published: boolean;
    holders: number;
    accepted: number;
    total: number;
    share: number;
    required_count: number;
    qualifies: boolean;
    months_left: number;
    unheard: number;
    at_risk: boolean;
}

interface ResidentAcceptance {
    total_residents: number;
    required_share: number;
    required_facts: number;
    accepted_facts: number;
    missing_facts: number;
    gate_open: boolean;
    facts: ResidentFactAcceptance[];
    warning?: string;
}

interface InformationProgress {
    nodes: ChainNode[];
    departments: DepartmentCoverage[];
    gate_fact_count: number;
    belief_floor: number;
    permeation_months: number;
    resident: ResidentAcceptance;
}

interface Props {
    progress: InformationProgress | null;
    // 结局已定：进度定格，不再给"下一步"指引。
    finished?: boolean;
}

// 链节点的点亮条件说明：空状态与"下一步"都靠它，避免面板只剩裸 0/3。
const nodeHint: Record<string, string> = {
    "player_actions:receiver_verify_accompany": "点亮条件：第一位接收者独立完成对你所分享事实的核验——陪同 TA 完成回查。",
    "special:replication_progress": "点亮条件：接收者开始把核验能力传下去——链每推进一环，这里跳动一次。",
    "special:independent_receivers_met": "点亮条件：出现不止一位不依赖你逐日授意的接收者。",
    "special:living_chain_confirmed": "点亮条件：感染、复制、隐匿齐备——链不需要你逐日维持也能复制。",
    "special:public_fact_cross_dept": "点亮条件：核心真相成为跨部门、可独立复核的公共事实。",
    "special:info_vigil_eve": "点亮条件：结局临近——剩下的事是守住宿主活到结算。",
};

export const InformationProgressPanel = memo(function InformationProgressPanel({ progress, finished }: Props) {
    const fragmentLib = useFragmentLibrary();
    if (!progress) return null;
    const need = progress.gate_fact_count;
    const nothingLit = progress.nodes.every(node => !node.lit);
    const absorbedTotal = progress.departments.reduce((sum, dept) => sum + (dept.above_floor || 0), 0);
    const residentFacts = progress.resident?.facts ?? [];
    // 已计入的排在最前；成熟局可能有 20+ 条部门事实，只展开最有用的几条。
    const shownResidentFacts = residentFacts.slice(0, 6);
    const freshStart = nothingLit && absorbedTotal === 0;
    const nextNode = progress.nodes.find(node => !node.lit);

    return (
        <Box w="full" p={3} bg="blue.50" border="1px solid" borderColor="blue.200" borderRadius="md">
            <Heading size="xs" color="blue.800" mb={2}>《共证》进度</Heading>
            <Text fontSize="xs" color="gray.600" mb={3}>
                结局门槛：每个部门有 {need} 份事实「渗透成熟」——浓度 ≥ {progress.belief_floor.toFixed(2)} 并连续保持 {progress.permeation_months} 个月才算数。刚分享的事实还没成熟，看下方「还差几月」。
                同一条事实要反复讲：停讲后信念会淡忘，跌破 {progress.belief_floor.toFixed(2)} 就从 0 重新渗透。
            </Text>

            {freshStart && (
                <Box p={2} mb={3} bg="white" borderRadius="sm" border="1px dashed" borderColor="blue.300">
                    <Text fontSize="xs" color="gray.700">
                        链还没有开始。路径：用「探查」取得可核验的材料（确信 B ≥ {progress.belief_floor.toFixed(2)} 才可分享）→
                        用「分享事实」把它交给能独立查账的人 → 对方吸收后，本面板开始点亮。
                    </Text>
                </Box>
            )}

            <Text fontSize="xs" fontWeight="bold" color="blue.700" mb={1}>链节点</Text>
            <HStack wrap="wrap" gap={2} mb={1}>
                {progress.nodes.map(node => (
                    <Badge
                        key={node.key}
                        colorPalette={node.lit ? "green" : "gray"}
                        variant={node.lit ? "solid" : "outline"}
                    >
                        {node.title}{node.count ? ` ×${node.count}` : ""}
                    </Badge>
                ))}
            </HStack>
            {finished && (
                <Text fontSize="xs" color="gray.600" mb={3}>
                    本局已结算——链的状态在此定格，不再有下一步。
                </Text>
            )}
            {!finished && nextNode && (
                <Text fontSize="xs" color="gray.600" mb={3}>
                    下一步 ·「{nextNode.title}」：{nodeHint[nextNode.key] || "继续推进《共证》线。"}
                </Text>
            )}
            {!nextNode && <Box mb={3} />}

            <Text fontSize="xs" fontWeight="bold" color="blue.700" mb={1}>居民接受（结局的另一半门槛）</Text>
            <Text fontSize="xs" color="gray.600" mb={2}>
                事实进入居民层有两条路：分享先喂部门，部门把同一事实「渗透成熟」后，本部门居民才会开始接受
                （目标约为部门信念的 9 折）；核验 → 公开发布则让全体居民一次听到（约 0.5–0.6，再继续扩散）。
                需要 {progress.resident?.required_facts ?? need} 条事实，每条都有
                ≥ {Math.round((progress.resident?.required_share ?? 0.6) * 100)}% 的居民达到 0.75。
            </Text>
            {progress.resident && progress.resident.accepted_facts < progress.resident.required_facts && (
                <Text fontSize="xs" color="orange.700" mb={2}>
                    还差 {progress.resident.required_facts - progress.resident.accepted_facts} 条：核验需要你对某条核心事实的确信 ≥ 0.85，
                    发布需要它已核验且确信 ≥ 0.80。若另一条核心事实还不够，先与 Judicial「建立联系」，
                    再用「定向调查」把它抬到 0.85，然后核验（15 AP）→ 公开发布（20 AP）。
                </Text>
            )}
            {progress.resident && progress.resident.total_residents > 0 ? (
                <>
                    <HStack wrap="wrap" gap={2} mb={2}>
                        <Badge colorPalette={progress.resident.gate_open ? "green" : "gray"}
                            variant={progress.resident.gate_open ? "solid" : "outline"}>
                            已计入 {Math.min(progress.resident.accepted_facts, progress.resident.required_facts)}/{progress.resident.required_facts} 条
                        </Badge>
                        <Text fontSize="xs" color="gray.600">
                            分母 {progress.resident.total_residents} 位居民
                            {progress.resident.missing_facts > 0 ? `，还缺 ${progress.resident.missing_facts} 条` : "，已达门槛"}
                        </Text>
                    </HStack>
                    {residentFacts.length === 0 && (
                        <Text fontSize="xs" color="gray.600" mb={3}>
                            还没有居民听到任何事实。继续把事实分享给部门并维持到渗透成熟（本部门居民会随后接受），
                            或核验后「公开发布证据」让全体居民一次听到。
                        </Text>
                    )}
                    <SimpleGrid columns={2} gap={2} mb={3}>
                        {shownResidentFacts.map(fact => (
                            <Box key={fact.fact_id} p={1.5} bg="white" borderRadius="sm" border="1px solid"
                                borderColor={fact.at_risk ? "orange.300" : fact.qualifies ? "green.300" : "gray.200"}>
                                <Text fontSize="xs" fontWeight="bold"
                                    color={fact.at_risk ? "orange.700" : fact.qualifies ? "green.700" : "gray.700"}>
                                    {fragmentTitle(fragmentLib, fact.fact_id)}
                                    {fact.at_risk ? " · 压线" : fact.qualifies ? " · 已计入" : ""}
                                </Text>
                                <Text fontSize="2xs" color={fact.qualifies ? "green.600" : "gray.500"}>
                                    接受 {fact.accepted}/{fact.total}（需 {fact.required_count} 人，{Math.round(fact.share * 100)}%）
                                </Text>
                                <Text fontSize="2xs" color={fact.at_risk ? "orange.600" : "gray.500"}>
                                    {fact.qualifies
                                        ? (fact.at_risk ? "再少一位接受者就会掉出计数" : "已过门槛")
                                        : !fact.published
                                            ? "未发布——居民不会继续扩散"
                                            : fact.months_left > 0
                                                ? `按当前人口约 ${fact.months_left} 个月后达门槛，还差 ${Math.max(0, fact.required_count - fact.accepted)} 人`
                                                : "按当前事实浓度达不到 60%（提高部门信念或公开发布）"}
                                    {fact.unheard > 0 ? `；${fact.unheard} 人从未听到` : ""}
                                </Text>
                            </Box>
                        ))}
                    </SimpleGrid>
                    {residentFacts.length > shownResidentFacts.length && (
                        <Text fontSize="2xs" color="gray.500" mb={2}>
                            另有 {residentFacts.length - shownResidentFacts.length} 条部门事实在向居民扩散，未展开。
                        </Text>
                    )}
                    {progress.resident.warning && (
                        <Text fontSize="xs" color="orange.700" mb={3}>{progress.resident.warning}</Text>
                    )}
                </>
            ) : (
                <Text fontSize="xs" color="gray.600" mb={3}>
                    驻地没有可统计的存活居民，居民接受层无法成立。
                </Text>
            )}

            <Text fontSize="xs" fontWeight="bold" color="blue.700" mb={1}>部门渗透进度（成熟事实数 / 门槛 {need}）</Text>
            {absorbedTotal === 0 && (
                <Text fontSize="xs" color="gray.600" mb={1}>
                    还没有任何部门开始持有事实——第一次「分享事实」被吸收后，这里出现第一个计数；再连续保持 {progress.permeation_months} 个月才成熟。
                </Text>
            )}
            <SimpleGrid columns={3} gap={2} mb={3}>
                {progress.departments.map(dept => {
                    const matured = dept.matured || 0;
                    const done = matured >= need;
                    const permeating = (dept.permeating || []);
                    return (
                        <Box key={dept.name} p={1.5} bg="white" borderRadius="sm" border="1px solid"
                            borderColor={done ? "green.300" : "gray.200"}>
                            <Text fontSize="xs" fontWeight="bold" color={done ? "green.700" : "gray.700"}>
                                {dept.name}
                            </Text>
                            <Text fontSize="xs" color={done ? "green.600" : "gray.500"}>
                                成熟 {Math.min(matured, need)}/{need}{matured > need ? ` (+${matured - need})` : ""}
                            </Text>
                            {!done && permeating.length > 0 && (
                                <Text fontSize="2xs" color={permeating.some(p => p.belief - progress.belief_floor <= 0.06) ? "orange.600" : "blue.600"} mt={0.5}
                                    title={permeating.slice(0, 3).map(p => fragmentTooltip(fragmentLib, p.fact_id)).join("\n\n")}>
                                    渗透中：{permeating.slice(0, 3).map(p =>
                                        `${fragmentTitle(fragmentLib, p.fact_id)} 信念${p.belief.toFixed(2)}/差${p.months_left}月` +
                                        (p.belief - progress.belief_floor <= 0.06 ? "（将掉出，补讲同一条）" : "")
                                    ).join("、")}
                                    {permeating.length > 3 ? ` 等${permeating.length}项` : ""}
                                </Text>
                            )}
                            {!done && permeating.length === 0 && dept.above_floor > 0 && (
                                <Text fontSize="2xs" color="orange.600" mt={0.5}>
                                    有 {dept.above_floor} 份过地板，但渗透刚起步（差约 {progress.permeation_months} 月）——中途跌破地板会重新计时
                                </Text>
                            )}
                        </Box>
                    );
                })}
            </SimpleGrid>
        </Box>
    );
});
