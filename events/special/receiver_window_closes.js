defineEvent({
  id: "receiver_window_closes",
  title: "回查的窗口合上了",
  description: "第一位接收者被调去了别的班次。你再去问那份材料的回查，接手的书记官说，原经办人已经不在这个窗口，重新排要按新单子来。陪同回查这件事，从『还没有做』变成了『错过了』。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 内容厚度补点：给长期停留的『陪同回查』一个到期节点，避免同一张一次性
  // 卡在整局里无限重复。只读日历，不写资格。
  trigger: timestampAtOrAfter(124, 1), // initial calibration, TODO(balance)
  effects: [
    professionMetricDeltaAll("panic_value", 0), // 纯叙事补点：不改任何状态
  ],
});
