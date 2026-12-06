@Entry
@Component
struct Index {
  @State teacherIp: string = ''
  @State studentName: string = 'Harmony 平板'
  @State status: string = '未连接教师端（TCP 5555）'

  build() {
    Column({ space: 14 }) {
      Text('天眼学生端').fontSize(24).fontWeight(FontWeight.Bold)
      TextInput({ placeholder: '教师 IP', text: this.teacherIp }).onChange(v => this.teacherIp = v)
      TextInput({ placeholder: '学生名称', text: this.studentName }).onChange(v => this.studentName = v)
      Button('连接').onClick(() => this.status = `待连接 ${this.teacherIp}:5555`)
      Text(this.status).fontColor(Color.Gray)
      Row({ space: 8 }) {
        Button('举手').onClick(() => this.status = '已发送举手请求')
        Button('消息').onClick(() => this.status = '消息功能已就绪')
        Button('请求广播').onClick(() => this.status = '已发送广播请求')
      }
      Text('工具栏在操作时展开，离开后收起，不遮挡其它应用。').fontColor(Color.Gray)
    }.padding(20).width('100%').height('100%')
  }
}
