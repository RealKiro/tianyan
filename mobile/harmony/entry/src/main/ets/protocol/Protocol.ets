/**
 * 天眼控制通道帧编解码。
 *
 * 与 Go 内核 internal/protocol 完全一致：
 *   [1 字节类型][4 字节大端长度][payload]
 * JSON 控制消息类型为 0x01，payload 为 UTF-8 的 {"type":...,"data":...}
 */
import { util } from '@kit.ArkTS';

export const FRAME_JSON: number = 0x01;

class Envelope {
  type: string = '';
  data: string = '';
}

export class FrameCodec {
  /** 把一条 JSON 控制消息编码成完整帧。 */
  static encode(type: string, dataJson: string): ArrayBuffer {
    const env = new Envelope();
    env.type = type;
    env.data = dataJson;
    const payload = new util.TextEncoder().encodeInto(JSON.stringify(env));
    const out = new Uint8Array(5 + payload.length);
    out[0] = FRAME_JSON;
    // 大端写入 uint32 长度
    out[1] = (payload.length >>> 24) & 0xff;
    out[2] = (payload.length >>> 16) & 0xff;
    out[3] = (payload.length >>> 8) & 0xff;
    out[4] = payload.length & 0xff;
    out.set(payload, 5);
    return out.buffer as ArrayBuffer;
  }
}

/** 服务端下发的控制消息（已解析）。 */
export class IncomingMessage {
  type: string = '';
  data: string = '';

  constructor(type: string, data: string) {
    this.type = type;
    this.data = data;
  }
}

/**
 * 流式解析器：TCP 是字节流，一次 on('message') 可能给半个帧或多个帧，
 * 因此必须自己缓存未消费的尾部。
 */
export class FrameParser {
  private rest: Uint8Array = new Uint8Array(0);

  push(chunk: ArrayBuffer): IncomingMessage[] {
    const inc = new Uint8Array(chunk);
    const merged = new Uint8Array(this.rest.length + inc.length);
    merged.set(this.rest, 0);
    merged.set(inc, this.rest.length);

    const out: IncomingMessage[] = [];
    let off = 0;
    while (merged.length - off >= 5) {
      if (merged[off] !== FRAME_JSON) {
        off += 1; // 非 JSON 帧（图像/文件）在学生端忽略，跳过类型字节重新同步
        continue;
      }
      const len = (((merged[off + 1] << 24) | (merged[off + 2] << 16) |
        (merged[off + 3] << 8) | merged[off + 4]) >>> 0);
      if (merged.length - off - 5 < len) {
        break; // 半包，等下一批
      }
      const payload = merged.subarray(off + 5, off + 5 + len);
      const text = util.TextDecoder.create('utf-8').decodeToString(payload);
      try {
        const parsed = JSON.parse(text) as IncomingMessage;
        out.push(new IncomingMessage(parsed.type ?? '', parsed.data ?? ''));
      } catch (e) {
        // 单条坏消息不应打断整条连接
      }
      off += 5 + len;
    }
    this.rest = merged.subarray(off);
    return out;
  }

  reset(): void {
    this.rest = new Uint8Array(0);
  }
}
