# 爪爪键盘

爪爪键盘是一款会陪你打字的 Windows 桌宠。项目创意与交互需求由作者提出，第一阶段的程序代码、内置猫狗贴图及动画由 OpenAI Codex（AI 编程助手）制作。

第一阶段交互原型，版本 0.1.0。从 [Windows 下载页](https://github.com/rachelchuanye/paw-keyboard/releases/tag/v0.1.0) 下载与电脑架构相符的 ZIP，解压后双击 `PawKeyboard.exe`。中文菜单从托盘爪印图标或宠物的右键菜单打开。首次使用请看同包的《使用说明.txt》。

![猫狗的待机、拍键与按鼠标姿态](tests/动作预览.png)

## 实现与目录

| 位置 | 职责 |
| --- | --- |
| src/main_windows.go | Windows 消息循环、托盘、拖动、位置锁定、屏幕工作区及 DPI 适配 |
| src/input_windows.go、src/events.go | 注册及移除后台 Raw Input 设备，解码当前事件的按下和松开标志 |
| src/model.go | 敲击与鼠标状态仲裁、视线方向、本地设置 |
| src/art.go、src/assets/ | 内嵌透明素材、缩放、固定锚点与图层合成 |
| src/surface_windows.go | 预乘 Alpha 的 BGRA 位图与 UpdateLayeredWindow |
| src/model_test.go、tests/ | 可在开发机运行的测试、实际合成的画面与验收记录 |
| tools/ | 原始绘图脚本与 Windows 发布包构建脚本 |
| dist/stage1/ | 第一阶段独立运行包 |

窗口始终置顶，普通操作不争抢前台应用的输入焦点。按下前爪的动作由当前时间计算。连续输入直接切换最近一次拍键，最迟在最后一个按键按下后约 124 毫秒回到键盘待机姿势，显示时刻受系统绘制调度影响。鼠标按住期间右爪优先响应鼠标，键盘敲击交给左爪。暂停会注销输入设备监听并清空当前动作。

图层按 320 × 240 设计单位绘制，素材保存为两倍分辨率。底图含头部花纹、躯干与桌面物件。眼睛位移及闭眼、两只前爪分别覆盖在固定坐标上。猫狗有独立花色与轮廓。三档大小与系统 DPI 共同决定实际像素宽度，缩放后的图层会缓存。桌宠移动只改变窗口位置。

Windows 后台输入订阅与分层窗口分别参考 [WM_INPUT](https://learn.microsoft.com/en-us/windows/win32/inputdev/wm-input) 和 [Window Features](https://learn.microsoft.com/en-us/windows/win32/winmsg/window-features)。

## 构建与复验

使用 Go 1.22 或更高版本与 Python 3，在项目根目录执行以下命令。应用本身只依赖 Go 标准库与 Windows 系统 DLL。

```sh
go test -v ./src
python3 tools/package.py
```

Windows 的 Python 启动器也可用 `py -3 tools/package.py`。重画素材时使用 Node 与 sharp 执行 `node tools/art.cjs`。日常构建直接使用随源码保存的 PNG。设置环境变量 `PAW_PREVIEW` 为输出 PNG 路径后运行 `go test -count=1 ./src`，可以用实际桌宠渲染器导出姿态对照图。

## 后续阶段

第二阶段将独立实现照片裁切、用户自配生成服务、并排结果预览、重试与本地宠物库。拟优先生成固定坐标的头部贴图与毛色，保留模板爪子的运动轨迹。体型比例与四肢花纹的还原度会受模板限制。开发版拟由用户向所选服务商获取密钥并承担该账号的调用费用，在发送照片前展示服务商与传输确认。当前阶段无云服务调用。

第三阶段将在 Windows 真机执行系统集成验收，并在照片链路接入后补充服务故障与离线复用验证。[第一阶段验证记录](tests/验证记录.md)
