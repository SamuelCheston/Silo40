import { memo, useState } from "react";
import { Box, Button, HStack, Text, VStack, Badge } from "@chakra-ui/react";
import { Agent, AgentStats, Silo } from "../logic/models";
import { useFragmentLibrary, fragmentTitle, fragmentTooltip } from "../logic/fragmentLibrary";
import { Zap, Eye, Star, Megaphone, Users, Clock, Shield, Flame, ChevronDown, ChevronUp } from 'lucide-react';
import { Tooltip } from "./ui/tooltip";
import { ResourcePanel } from "./ResourcePanel";
import { professionLabel } from "../logic/labels";

interface HeaderStatsProps {
    agent: Agent | null;
    silo: Silo | null;
    agentStats: AgentStats | null;
    // 最近一次结算的死因归因行（后端月度日志），挂在人口读数上。
    deathNote?: string | null;
}

// 驻地原型 (19-opening-variability §3)：档名与一句话机制说明随顶栏原生呈现，
// 界面本身说清"这局你面对什么"，不用引导弹窗。文案与后端
// engine/archetype.go 的 ArchetypeConfig 保持一致。
const ARCHETYPE_INFO: Record<string, { name: string; description: string; color: string }> = {
    bedrock: {
        name: '磐石',
        description: 'IT 控制强化：幕后威势更高且退得更慢，探查更容易被抽样怀疑——信息线变贵，磨 W 期更长。',
        color: 'gray',
    },
    rift: {
        name: '裂隙',
        description: '控制松弛、秩序波动放大：幕后威势更低、探查更不易被抽样，但恐慌与叛乱更容易抬升——容易传话，不容易稳住。',
        color: 'purple',
    },
    famine: {
        name: '荒年',
        description: '资源匮乏：初始资源水位更低、短缺危机更早且更密——日历与 AP 被维生挤占，留给流通与组织的时间变少。',
        color: 'orange',
    },
};

export const HeaderStats = memo(function HeaderStats({ agent, silo, agentStats, deathNote }: HeaderStatsProps) {
    const fragmentLib = useFragmentLibrary();
    const [showDetails, setShowDetails] = useState(false);
    if (!agent || !silo || !agentStats) return null;

    return (
        <Box 
            w="full" 
            bg="white" 
            borderBottom="1px solid" 
            borderColor="gray.200" 
            py={2} 
            px={6} 
            position="sticky" 
            top={0} 
            zIndex={100}
        >
            <HStack justify="space-between" wrap="wrap" gap={4}>
                {/* Time & Silo Info */}
                <HStack gap={3} wrap="wrap">
                    <HStack gap={1}>
                        <Clock size={16} color="#4A5568" />
                        <Text fontSize="sm" fontWeight="bold">
                            {silo.current_year} 年 {silo.current_month} 月
                        </Text>
                    </HStack>
                    <Badge colorPalette="blue" variant="subtle">{silo.name}</Badge>
                    {silo.archetype && ARCHETYPE_INFO[silo.archetype] && (
                        <Tooltip content={ARCHETYPE_INFO[silo.archetype].description}>
                            <Badge colorPalette={ARCHETYPE_INFO[silo.archetype].color} variant="subtle" cursor="help">
                                驻地原型：{ARCHETYPE_INFO[silo.archetype].name}
                            </Badge>
                        </Tooltip>
                    )}
                </HStack>

                {/* 每月真正要看的六项：合法性、叛乱、人口、补给、行动点、猜忌 */}
                <HStack gap={4} wrap="wrap">
                    <Tooltip content="市长的正统性。随管理决策与事件变化，也会受叛乱侵蚀。">
                        <HStack gap={1} cursor="help">
                            <Shield size={16} color="#3182ce" />
                            <Text fontSize="sm" fontWeight="bold" color="blue.600">
                                {(silo.legitimacy || 0).toFixed(2)}
                            </Text>
                        </HStack>
                    </Tooltip>

                    <Tooltip content="地堡叛乱度。受居民不满情绪和激进阵营影响。">
                        <HStack gap={1} cursor="help">
                            <Flame size={16} color="#e53e3e" />
                            <Text fontSize="sm" fontWeight="bold" color="red.600">
                                {(silo.rebellion || 0).toFixed(2)}
                            </Text>
                        </HStack>
                    </Tooltip>

                    <Tooltip
                        content={
                            deathNote ? (
                                <VStack align="start" gap={1} p={1}>
                                    <Text fontWeight="bold" borderBottom="1px solid" borderColor="whiteAlpha.300" w="full" pb={1}>地堡总人口</Text>
                                    <Text color="red.300">{deathNote}</Text>
                                    <Text fontSize="10px" color="gray.400">死因按死亡率构成逐项拆分；库存耗尽、结构失稳与高叛乱都会抬升死亡。</Text>
                                </VStack>
                            ) : (
                                "地堡总人口。"
                            )
                        }
                    >
                        <HStack gap={1} cursor="help">
                            <Users size={16} color={deathNote ? "#e53e3e" : "#38a169"} />
                            <Text fontSize="sm" fontWeight="bold" color={deathNote ? "red.600" : "green.600"}>
                                {silo.total_population}
                            </Text>
                        </HStack>
                    </Tooltip>

                    <ResourcePanel silo={silo} types={["Supplies"]} />

                    <Tooltip 
                        content={
                            <VStack align="start" gap={1} p={1}>
                                <Text fontWeight="bold" borderBottom="1px solid" borderColor="whiteAlpha.300" w="full" pb={1}>行动点</Text>
                                <HStack justify="space-between" w="full">
                                    <Text>基础恢复/年:</Text>
                                    <Text color="green.300">+{agentStats.ap_base_recovery.toFixed(2)}</Text>
                                </HStack>
                                <HStack justify="space-between" w="full">
                                    <Text>威望加成/年:</Text>
                                    <Text color="green.300">+{agentStats.ap_prestige_bonus.toFixed(2)}</Text>
                                </HStack>
                                <Text fontWeight="bold" pt={1} color="blue.300">年度总恢复: {agentStats.ap_total_recovery.toFixed(2)}</Text>
                                <Text fontSize="10px" color="gray.400" mt={2} borderTop="1px solid" borderColor="whiteAlpha.200" pt={1}>
                                    上限: {agentStats.ap_max.toFixed(0)}
                                </Text>
                            </VStack>
                        }
                    >
                        <HStack gap={1} cursor="help">
                            <Zap size={16} color="#3182ce" />
                            <Text fontSize="sm" fontWeight="bold" color="blue.600">
                                {Math.floor(agent.action_points)} 行动点
                            </Text>
                        </HStack>
                    </Tooltip>

                    <Tooltip 
                        content={
                            <VStack align="start" gap={1} p={1}>
                                <Text fontWeight="bold" borderBottom="1px solid" borderColor="whiteAlpha.300" w="full" pb={1}>怀疑度</Text>
                                <Text>当前等级: {agent.suspicion_level.toFixed(2)}</Text>
                                <Text fontSize="10px" color="gray.400">达到 1.00 会触发身份暴露结局。怀疑度随时间下降，每年减少 0.05。</Text>
                                <VStack align="start" gap={0} mt={1}>
                                    <Text fontSize="10px">累积来源</Text>
                                    <Text fontSize="10px" color="red.300">· 留下痕迹的探查</Text>
                                    <Text fontSize="10px" color="red.300">· 涉及怀疑度的职业行动与行动反查</Text>
                                </VStack>
                            </VStack>
                        }
                    >
                        <HStack gap={1} cursor="help">
                            <Eye size={16} color={agent.suspicion_level >= 1 ? "#e53e3e" : "#38a169"} />
                            <Text fontSize="sm" fontWeight="bold" color={agent.suspicion_level >= 1 ? "red.600" : "green.600"}>
                                {agent.suspicion_level.toFixed(2)}
                            </Text>
                        </HStack>
                    </Tooltip>
                </HStack>

                {/* Identity + 入口：其余状态收进「更多状态」 */}
                <HStack gap={3} wrap="wrap">
                    <HStack gap={2}>
                        <Text fontSize="xs" color="gray.500">{agent.name}</Text>
                        <Badge colorPalette="purple" size="sm">{professionLabel(agent.profession)}</Badge>
                    </HStack>
                    <Button
                        size="xs"
                        variant="ghost"
                        colorPalette="gray"
                        aria-expanded={showDetails}
                        onClick={() => setShowDetails(v => !v)}
                    >
                        {showDetails ? '收起' : '更多状态'}
                        {showDetails ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                    </Button>
                </HStack>
            </HStack>

            {showDetails && (
                <Box
                    position="absolute"
                    right={6}
                    top="100%"
                    mt={2}
                    w="380px"
                    maxW="calc(100vw - 48px)"
                    bg="white"
                    border="1px solid"
                    borderColor="gray.200"
                    borderRadius="lg"
                    boxShadow="lg"
                    p={4}
                    zIndex={200}
                >
                    <VStack align="stretch" gap={4}>
                        <Box>
                            <Text fontSize="xs" fontWeight="bold" color="gray.500" mb={2}>全部资源</Text>
                            <ResourcePanel silo={silo} />
                        </Box>
                        <HStack gap={6} align="start">
                            <Box>
                                <Text fontSize="xs" color="gray.500">政治威望</Text>
                                <HStack gap={1}>
                                    <Star size={14} color="#d69e2e" />
                                    <Text fontWeight="bold" color="orange.600">{Math.floor(agentStats.political_prestige)}</Text>
                                </HStack>
                                <Text fontSize="10px" color="gray.400">50×(野心+影响力)</Text>
                            </Box>
                            <Box>
                                <Text fontSize="xs" color="gray.500">宣传力度</Text>
                                <HStack gap={1}>
                                    <Megaphone size={14} color="#d53f8c" />
                                    <Text fontWeight="bold" color="pink.600">{agentStats.propaganda_level.toFixed(1)}</Text>
                                </HStack>
                                <Text fontSize="10px" color="gray.400">倍率 ×{agentStats.propaganda_multiplier.toFixed(2)}</Text>
                            </Box>
                        </HStack>
                        <Box>
                            <Text fontSize="xs" fontWeight="bold" color="gray.500" mb={1}>特质</Text>
                            <HStack wrap="wrap" gap={1}>
                                {agent.traits?.length
                                    ? agent.traits.map(t => <Badge key={t} colorPalette="yellow" size="xs">{t}</Badge>)
                                    : <Text fontSize="xs" color="gray.400">无</Text>}
                            </HStack>
                        </Box>
                        <Box>
                            <Text fontSize="xs" fontWeight="bold" color="gray.500" mb={1}>已知碎片</Text>
                            <HStack wrap="wrap" gap={1}>
                                {agent.known_fragments?.length
                                    ? agent.known_fragments.map(f => (
                                        <Badge key={f} colorPalette="purple" size="xs" variant="solid" title={fragmentTooltip(fragmentLib, f)}>
                                            {fragmentTitle(fragmentLib, f)}
                                        </Badge>
                                    ))
                                    : <Text fontSize="xs" color="gray.400">无</Text>}
                            </HStack>
                        </Box>
                    </VStack>
                </Box>
            )}
        </Box>
    );
});
