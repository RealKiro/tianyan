import { TeacherClient, ClientHooks, HelloPayload } from '../net/TeacherClient';
import { IncomingMessage } from '../protocol/Protocol';

@Entry
@Component
struct Index {
  @State teacherIp: string = '192.168.1.10'
  @State studentName: string = 'Harmony 平板'
  @State studentGroup: string = '第一组'
  @State status: string = '未连接教师端（TCP 5555）'
  @State connected: boolean = false
  @State logLines: string[] = []
  @State draft: string = ''

  private client: TeacherClient | undefined = undefined

  aboutToAppear(): void {
    const hooks = new ClientHooks()
    hooks.onStatus = (text: string, ok: boolean) => {
      this.status = text
      this.connected = ok
    }
    hooks.onMessage = (msg: IncomingMessage) => {
      this.append(`← ${msg.type} ${msg.data}`)
    }
    this.client = new TeacherClient(hooks)
  }

  aboutToDisappear(): void {
    this.client?.disconnect()
  }

  private append(line: string): void {
    const next = this.logLines.slice()
    next.push(line)
    this.logLines = next.length > 60 ? next.slice(next.length - 60) : next
  }

  private async connect(): Promise<void> {
    const ip = this.teacherIp.trim()
    if (ip.length === 0) {
      this.status = '请先填写教师机 IP'
      return
    }
    const hello = new HelloPayload()
    hello.name = this.studentName
    hello.studentId = this.studentName
    hello.group = this.studentGroup
    try {
      await this.client?.connect(ip, 5555, hello)
      this.append(`已连接 ${ip}:5555`)
    } catch (e) {
      this.status = `连接失败：${(e as Error).message}`
      this.connected = false
    }
  }

  build() {
    Column({ space: 12 }) {
      Text('天眼学生端').fontSize(22).fontWeight(FontWeight.Bold)

      TextInput({ placeholder: '教师 IP', text: this.teacherIp })
        .onChange((v: string) => { this.teacherIp = v })
        .enabled(!this.connected)
      Row({ space: 8 }) {
        TextInput({ placeholder: '学生名称', text: this.studentName })
          .layoutWeight(1)
          .onChange((v: string) => { this.studentName = v })
        TextInput({ placeholder: '分组', text: this.studentGroup })
          .width(110)
          .onChange((v: string) => { this.studentGroup = v })
      }

      Row({ space: 10 }) {
        Button(this.connected ? '断开' : '连接')
          .backgroundColor(this.connected ? '#B42318' : '#2F6BFF')
          .onClick(() => {
            if (this.connected) {
              this.client?.disconnect()
            } else {
              this.connect()
            }
          })
        Text(this.status).fontSize(13).fontColor(this.connected ? '#12805C' : Color.Gray)
          .layoutWeight(1).maxLines(2)
      }

      Row({ space: 8 }) {
        Button('举手').enabled(this.connected)
          .onClick(() => {
            this.client?.raiseHand()
            this.append('→ ask 举手')
          })
        Button('请求广播').enabled(this.connected)
          .onClick(() => {
            this.client?.requestBroadcast()
            this.append('→ broadcast_req')
          })
      }

      Row({ space: 8 }) {
        TextInput({ placeholder: '给老师发消息', text: this.draft })
          .layoutWeight(1)
          .enabled(this.connected)
          .onChange((v: string) => { this.draft = v })
        Button('发送').enabled(this.connected && this.draft.trim().length > 0)
          .onClick(() => {
            const text = this.draft.trim()
            this.client?.speak(text)
            this.append(`→ msg ${text}`)
            this.draft = ''
          })
      }

      Column() {
        List({ space: 4 }) {
          ForEach(this.logLines, (line: string) => {
            ListItem() {
              Text(line).fontSize(12).fontColor('#333333').width('100%')
            }
          }, (line: string) => line)
        }
        .layoutWeight(1)
        .width('100%')
      }
      .layoutWeight(1)
      .width('100%')
      .padding(8)
      .backgroundColor('#F5F6F8')
      .borderRadius(10)

      Text('协议与桌面端一致：长度前缀 JSON 帧，端口 5555。').fontSize(11).fontColor(Color.Gray)
    }
    .padding(18)
    .width('100%')
    .height('100%')
    .alignItems(HorizontalAlign.Start)
  }
}
