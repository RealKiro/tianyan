/**
 * 教师端 TCP 客户端（HarmonyOS）。
 *
 * 复用桌面/移动端同一条控制通道：长度前缀 JSON 帧，默认端口 5555。
 * 教师端会按 hello 里的 name/studentId/group 建立名册，因此连接后
 * 立即发送 hello；后续可发 ask（举手）、msg（发言）、broadcast_req（请求广播）。
 */
import { socket } from '@kit.NetworkKit';
import { BusinessError } from '@kit.BasicServicesKit';
import { FrameCodec, FrameParser, IncomingMessage } from '../protocol/Protocol';

export class HelloPayload {
  name: string = '';
  studentId: string = '';
  group: string = '';
  os: string = 'harmonyos';
  width: number = 0;
  height: number = 0;
}

export class ClientHooks {
  onStatus: (text: string, connected: boolean) => void = () => {};
  onMessage: (msg: IncomingMessage) => void = () => {};
}

export class TeacherClient {
  private tcp: socket.TCPSocket | undefined = undefined;
  private parser: FrameParser = new FrameParser();
  private hooks: ClientHooks;
  private connected: boolean = false;

  constructor(hooks: ClientHooks) {
    this.hooks = hooks;
  }

  isConnected(): boolean {
    return this.connected;
  }

  async connect(host: string, port: number, hello: HelloPayload): Promise<void> {
    if (this.connected) {
      await this.disconnect();
    }
    this.parser.reset();
    const tcp = socket.constructTCPSocketInstance();
    this.tcp = tcp;

    tcp.on('message', (info: socket.SocketMessageInfo) => {
      const msgs = this.parser.push(info.message);
      for (const m of msgs) {
        this.hooks.onMessage(m);
      }
    });
    tcp.on('close', () => {
      this.connected = false;
      this.hooks.onStatus('连接已断开', false);
    });
    tcp.on('error', (err: BusinessError) => {
      this.connected = false;
      this.hooks.onStatus(`连接异常：${err.message}`, false);
    });

    const options: socket.TCPConnectOptions = {
      address: { address: host, port: port, family: 1 },
      timeout: 6000
    };
    await tcp.connect(options);
    this.connected = true;
    this.hooks.onStatus(`已连接 ${host}:${port}`, true);
    this.send('hello', JSON.stringify(hello));
  }

  send(type: string, dataJson: string): void {
    const tcp = this.tcp;
    if (tcp === undefined || !this.connected) {
      return;
    }
    const options: socket.TCPSendOptions = { data: FrameCodec.encode(type, dataJson) };
    tcp.send(options).catch((err: BusinessError) => {
      this.hooks.onStatus(`发送失败：${err.message}`, this.connected);
    });
  }

  /** 举手：教师端会把它标记到名册上。 */
  raiseHand(): void {
    this.send('ask', JSON.stringify({ text: '举手' }));
  }

  /** 向教师端发一条文字消息。 */
  speak(text: string): void {
    this.send('msg', JSON.stringify({ text: text }));
  }

  /** 请求把自己的屏幕广播给全班（需教师在控制台批准）。 */
  requestBroadcast(): void {
    this.send('broadcast_req', JSON.stringify({}));
  }

  async disconnect(): Promise<void> {
    const tcp = this.tcp;
    this.connected = false;
    this.tcp = undefined;
    if (tcp !== undefined) {
      try {
        await tcp.close();
      } catch (e) {
        // 已关闭时忽略
      }
    }
    this.hooks.onStatus('未连接教师端（TCP 5555）', false);
  }
}
