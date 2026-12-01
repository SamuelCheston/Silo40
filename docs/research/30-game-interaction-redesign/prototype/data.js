/* 原型假数据：九个部门座位与议题卡。数值仅用于演示节奏，不代表平衡。 */
(function () {
  const DEPT_DEFS = [
    { id: "mayor", name: "市长办公室", npc: "韩市长", elite: true, need: "想把责任推给上一任", fear: "怕承诺兑现不了" },
    { id: "judicial", name: "司法部", npc: "罗法官", elite: true, need: "要一份能上庭的材料", fear: "怕再被越区压一次" },
    { id: "it", name: "IT 部", npc: "沈主任", elite: true, need: "压住越传越广的传言", fear: "怕上头发现他瞒了事" },
    { id: "police", name: "警察局", npc: "顾警长", elite: true, need: "不想再半夜出勤", fear: "怕手下先散" },
    { id: "medical", name: "医疗部", npc: "白医生", elite: true, need: "药品只够两个月", fear: "怕被要求先救谁" },
    { id: "supply", name: "补给部", npc: "陈主管", elite: false, need: "产量在掉", fear: "怕背配给不足的锅" },
    { id: "mechanical", name: "机械部", npc: "杜工头", elite: false, need: "零件撑不到下次大修", fear: "怕井下出事算他的" },
    { id: "mines", name: "矿业部", npc: "赵班长", elite: false, need: "井下有人听见怪声", fear: "怕被封井一起关在里面" },
    { id: "agri", name: "农业部", npc: "田农艺师", elite: false, need: "水培灯又坏了一排", fear: "怕收成数字被改" }
  ];

  // effects 的键固定为：legit / rebellion / supply / suspicion
  const CARDS = [
    {
      id: "leak",
      title: "供水管线泄漏",
      text: "十三层的供水管线在夜里爆了一次。井下还没停，压力表在掉，维修班在等一个签字。",
      options: [
        {
          id: "fix", label: "让机械部连夜抢修", dept: "mechanical", band: "中",
          desc: "杜工头带两个人下井，抢在停水前封住裂口",
          effects: { supply: 6, legit: -2 },
          delay: { months: 2, title: "抢修欠下的检修", desc: "机械部把大修又推后了一次", effects: { supply: -5 } }
        },
        {
          id: "ration", label: "让补给部先限水", dept: "supply", band: "高",
          desc: "陈主管按楼层配给，先保医疗与农业",
          effects: { supply: 3, rebellion: 2 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "让下面自己想办法",
          effects: { supply: -6, rebellion: 3 }
        }
      ]
    },
    {
      id: "bailiff",
      title: "越区执法记录",
      text: "一份法警调度记录流到了驻地：有人越过辖区抓人。纸上有编号，编号对不上。",
      options: [
        {
          id: "investigate", label: "让司法部调阅原件", dept: "judicial", band: "中",
          desc: "罗法官去档案室核对编号，可能要惊动值班的人",
          effects: { suspicion: 3, legit: 2 }, tag: "evidence",
          delay: { months: 2, title: "IT 的调阅回执", desc: "沈主任开始核对谁动过档案", effects: { suspicion: 4 } }
        },
        {
          id: "suppress", label: "让 IT 先压下去", dept: "it", band: "高",
          desc: "沈主任把记录从流转里抽走，代价是欠他一次",
          effects: { suspicion: -3, legit: -2 },
          delay: { months: 3, title: "被抽走的记录又出现了", desc: "有人复印了一份，开始在底层传", effects: { rebellion: 5, suspicion: 5 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "不碰这份记录",
          effects: { rebellion: 2, suspicion: 1 }
        }
      ]
    },
    {
      id: "rumor",
      title: "档案清洗传言",
      text: "底层在传：上面要清洗一批旧档案，连人名一起抹掉。没人知道源头，但每层都在小声说。",
      options: [
        {
          id: "address", label: "让市长公开说明", dept: "mayor", band: "中",
          desc: "韩市长站到广播前，承诺不会动平民档案",
          effects: { legit: 4, rebellion: -2 },
          delay: { months: 3, title: "市长的承诺到期", desc: "如果档案真的动了，这句话会被翻出来", effects: { legit: -6, rebellion: 3 } }
        },
        {
          id: "crackdown", label: "让 IT 清查传话的人", dept: "it", band: "中",
          desc: "沈主任调监控，抓两个带头的",
          effects: { rebellion: -4, suspicion: 6, legit: -3 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "等它自己过去",
          effects: { rebellion: 5 }
        }
      ]
    },
    {
      id: "mine",
      title: "井下的怪声",
      text: "矿业部报告：最深那段巷道夜里有人听见敲击声，节奏不像岩石。赵班长想封那段，但产量会掉。",
      options: [
        {
          id: "probe", label: "让矿业部下去查", dept: "mines", band: "低",
          desc: "赵班长带人下井，可能只是老管线",
          effects: { supply: 2, legit: 2 },
          delay: { months: 2, title: "查井的代价", desc: "一名工人受了伤，消息压不住", effects: { legit: -4, rebellion: 2 } }
        },
        {
          id: "seal", label: "让机械部封巷", dept: "mechanical", band: "高",
          desc: "杜工头封掉最深的一段，先保人",
          effects: { supply: -3, legit: 3 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "继续开采",
          effects: { rebellion: 3, supply: -2 }
        }
      ]
    },
    {
      id: "medicine",
      title: "药品只够两个月",
      text: "白医生把库存单放在桌上：按现在的用量，两个月后连止痛药都没有。她没有问怎么办，只是等着。",
      options: [
        {
          id: "ration", label: "让医疗部定量发放", dept: "medical", band: "高",
          desc: "白医生按病情分级，先保急症",
          effects: { legit: 3, rebellion: 1 }, tag: "relief"
        },
        {
          id: "priority", label: "让补给部优先采购", dept: "supply", band: "中",
          desc: "陈主管挪用别的配额换药",
          effects: { supply: -2, legit: 2 },
          delay: { months: 3, title: "别处的缺口", desc: "被挪走的配额在农业那边炸了", effects: { supply: -5, rebellion: 3 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "两个月后再说",
          effects: { legit: -5, rebellion: 3 }
        }
      ]
    },
    {
      id: "charter",
      title: "起草一份宪章",
      text: "罗法官拿出一叠空白纸：如果要让驻地不再靠某一个人的命令运转，就得有东西写下来，并且签。",
      options: [
        {
          id: "convene", label: "让市长召集起草", dept: "mayor", band: "中",
          desc: "韩市长出面，把各部门叫到同一张桌子",
          effects: { legit: 3 }, tag: "charter",
          delay: { months: 3, title: "IT 注意到了这张桌子", desc: "沈主任开始记录谁参加了起草", effects: { suspicion: 4 } }
        },
        {
          id: "draft", label: "让司法部先拟条文", dept: "judicial", band: "高",
          desc: "罗法官按判例写，慢，但能上庭",
          effects: { legit: 2, rebellion: 2 }, tag: "charter",
          delay: { months: 2, title: "条文泄露", desc: "有人把草案抄给了底层", effects: { rebellion: 4, legit: 2 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "现在谈这个太早",
          effects: { legit: -2 }
        }
      ]
    },
    {
      id: "hearing",
      title: "公开听证",
      text: "司法部可以开一次公开听证，把越区执法的事摆到台面上。警察局担心现场失控，IT 担心被点名。",
      options: [
        {
          id: "hold", label: "让司法部开听证", dept: "judicial", band: "中",
          desc: "罗法官主持，允许底层旁听",
          effects: { legit: 4, rebellion: -1 }, tag: "charter", tag2: "evidence",
          delay: { months: 2, title: "听证后的反扑", desc: "被点名的人开始找罗法官的麻烦", effects: { legit: -3, suspicion: 4 } }
        },
        {
          id: "guard", label: "让警察局维持秩序", dept: "police", band: "高",
          desc: "顾警长带人守门，只放有编号的人进",
          effects: { rebellion: -3, legit: 1, suspicion: 2 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "不开",
          effects: { rebellion: 4 }
        }
      ]
    },
    {
      id: "blackout",
      title: "停电",
      text: "三到七层同时黑了。机械部说是老线路，补给部说是用电超了。两边都在等对方先动手。",
      options: [
        {
          id: "repair", label: "让机械部抢修线路", dept: "mechanical", band: "中",
          desc: "杜工头拆一段旧线，先恢复照明",
          effects: { supply: 3, suspicion: 2 },
          delay: { months: 2, title: "拆掉的旧线", desc: "备件不够，下一次故障会更久", effects: { supply: -4 } }
        },
        {
          id: "cut", label: "让农业部先断电", dept: "agri", band: "高",
          desc: "田农艺师停掉一半水培灯，保居民区",
          effects: { supply: -2, legit: 2 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "让各层自己轮换",
          effects: { supply: -5, rebellion: 3 }
        }
      ]
    },
    {
      id: "harvest",
      title: "水培灯坏了一排",
      text: "农业部的收成数字比上月低了两成。田农艺师说不是种子的问题，是灯。换灯要零件，零件在机械部手里。",
      options: [
        {
          id: "repair", label: "让农业部先修灯", dept: "agri", band: "中",
          desc: "田农艺师带人换灯管，产量下月回一点",
          effects: { supply: 4, legit: -1 }, tag: "relief"
        },
        {
          id: "import", label: "让补给部外购", dept: "supply", band: "低",
          desc: "陈主管走黑市，价格高，来路不明",
          effects: { supply: 2, suspicion: 2 }, tag: "relief",
          delay: { months: 2, title: "来路不明的货", desc: "IT 查到了一张不该存在的采购单", effects: { suspicion: 5 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "先吃库存",
          effects: { supply: -5 }
        }
      ]
    },
    {
      id: "police",
      title: "警察的夜勤抱怨",
      text: "顾警长说手下已经连着三周半夜出勤，有人开始装病。再压下去，街上会先没人。",
      options: [
        {
          id: "adjust", label: "让警察局调整班次", dept: "police", band: "高",
          desc: "顾警长把夜勤减半，白天多巡",
          effects: { rebellion: -2, suspicion: -1, legit: -1 }
        },
        {
          id: "appease", label: "让市长去安抚", dept: "mayor", band: "中",
          desc: "韩市长承诺下月补休",
          effects: { legit: 2, supply: -2 },
          delay: { months: 2, title: "补休没有兑现", desc: "警察开始自己给自己放假", effects: { rebellion: 4 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "让他们忍着",
          effects: { rebellion: 3 }
        }
      ]
    },
    {
      id: "line1",
      title: "1 号专线的信号",
      text: "IT 部截到一段不该有的信号。沈主任说它来自 1 号，但内容被压过，只能解出一半。",
      options: [
        {
          id: "decode", label: "让 IT 部继续解码", dept: "it", band: "中",
          desc: "沈主任连夜解，可能解出人名",
          effects: { suspicion: 2 }, tag: "evidence",
          delay: { months: 3, title: "1 号的注意", desc: "那边开始回查这段信号的来源", effects: { suspicion: 5 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "不碰",
          effects: { legit: -1 }
        }
      ]
    },
    {
      id: "neighbor",
      title: "邻堡的求援",
      text: "跨堡信道收到一段短讯：邻堡缺药，愿意用一组旧编号换。信道的可靠度不高，可能是真的，也可能是钩子。",
      options: [
        {
          id: "trade", label: "让 IT 走跨堡信道", dept: "it", band: "低",
          desc: "沈主任用补给换编号，对方要求先交货",
          effects: { supply: -2, legit: 2 }, tag: "evidence",
          delay: { months: 4, title: "邻堡的债", desc: "对方说只收到一半，要求补", effects: { supply: -4, rebellion: 2 } }
        },
        {
          id: "refuse", label: "让补给部拒绝", dept: "supply", band: "高",
          desc: "陈主管封掉这条信道，先保自己",
          effects: { supply: 1, rebellion: 2 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "不回",
          effects: { legit: -2 }
        }
      ]
    },
    {
      id: "ration",
      title: "配给改革",
      text: "补给部提出按工时重分配给。做得多的人多拿，做不动的人少拿。会议室里没人反对，但也没人先走。",
      options: [
        {
          id: "reform", label: "让市长推行新配给", dept: "mayor", band: "中",
          desc: "韩市长签字，下月起按工时发",
          effects: { legit: 3, rebellion: -1 }, tag: "relief",
          delay: { months: 2, title: "被落下的人", desc: "伤残与老工人开始在门口聚集", effects: { rebellion: 5, legit: -2 } }
        },
        {
          id: "tighten", label: "让补给部统一收紧", dept: "supply", band: "高",
          desc: "陈主管把总量压一成，先保库存",
          effects: { supply: 4, rebellion: 3, legit: -2 }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "维持现状",
          effects: { supply: -4, rebellion: 2 }
        }
      ]
    },
    {
      id: "purge",
      title: "IT 要求清查",
      text: "沈主任把一份名单放在桌上：上面有六个名字，都是最近和司法部走得近的人。他说这是例行。",
      options: [
        {
          id: "comply", label: "让 IT 按名单清查", dept: "it", band: "高",
          desc: "沈主任带走六个人，传言会暂时安静",
          effects: { suspicion: -6, legit: -4, rebellion: 2 }
        },
        {
          id: "resist", label: "让警察局顶回去", dept: "police", band: "低",
          desc: "顾警长拒绝交人，等于公开站队",
          effects: { suspicion: 3, legit: 2 },
          delay: { months: 3, title: "穿小鞋", desc: "警察局的预算被砍，夜勤又少人", effects: { rebellion: 3, legit: -2 } }
        },
        {
          id: "ignore", label: "搁置不议", dept: null, ignore: true,
          desc: "不签，也不拦",
          effects: { suspicion: 2, rebellion: 3 }
        }
      ]
    }
  ];

  const ENDINGS = {
    council: {
      title: "公议",
      tone: "council",
      line: "驻地第一次不是靠一个人的命令运转。",
      text: "宪章被抄成很多份，贴在每一层的公告栏上。它不完美，条文互相打架，执行要靠人盯。但从这个月起，清洗一个人需要理由，而理由要写在纸上。你不在任何一份文件的签名栏里，但每个签名的人都被你推过一次。"
    },
    personal: {
      title: "人治",
      tone: "personal",
      line: "驻地活下来了，靠的是一个愿意负责的人。",
      text: "没有宪章，只有韩市长的一句话。补给撑住了，清查压下去了，街面安静了。所有人都知道这套秩序能撑多久取决于他还能站多久。你在他的影子后面，替他递过几次纸条。"
    },
    deep: {
      title: "深闭",
      tone: "deep",
      line: "门关上了，外面的事不再有人问。",
      text: "IT 的清查从名单开始，到没有名单结束。档案室上了新锁，专线被切断，底层不再谈论上面。地堡还在运转，配给还在发，只是没有人再记得曾经有一份越区执法的记录。你留下的痕迹被归进了另一份档案。"
    },
    fault: {
      title: "断层",
      tone: "fault",
      line: "先断的不是管线，是人。",
      text: "叛乱从矿井开始，沿着楼梯往上。警察局没有开枪，因为一半人已经不在岗位上。你做的那些安排，有的救过几个人，有的只是把冲突推迟了几个月。最后没有人再听广播。"
    },
    purge: {
      title: "除名",
      tone: "purge",
      line: "你的名字从名册上消失了。",
      text: "IT 没有审判，只是把名字划掉，然后通知下一层少一个人领配给。你留下的印记分散在几个人身上：有人记得你让他查过档案，有人记得你让他压过一条消息。他们都没有说话。"
    },
    famine: {
      title: "荒年",
      tone: "famine",
      line: "配给表先于秩序失效。",
      text: "补给见底的那个月，农业部的灯还亮着一半。人们开始用别的东西换吃的，然后开始不用东西换。你曾经把注意力放在更远的事情上，这没有错，只是不够。"
    }
  };

  const AUTO = {
    mayor: { effects: { legit: -1 }, text: "把一份责任推给了上一任" },
    judicial: { effects: { suspicion: 1 }, text: "私下抄了一份判例" },
    it: { effects: { suspicion: 1 }, text: "又加了一班监控" },
    police: { effects: { rebellion: -1 }, text: "把夜勤换成了白天" },
    medical: { effects: { legit: -1 }, text: "按自己的标准分了一次药" },
    supply: { effects: { supply: 1 }, text: "从别处挪了一点库存" },
    mechanical: { effects: { supply: -1 }, text: "把检修又推后了一周" },
    mines: { effects: { rebellion: 1 }, text: "让最吵的那班先上井" },
    agri: { effects: { supply: 1 }, text: "关掉了一排耗电的灯" }
  };

  const api = { DEPT_DEFS, CARDS, ENDINGS, AUTO };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  if (typeof window !== "undefined") window.ProtoData = api;
})();
