import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, streamPost } from './client'

function streamResponse(chunks:string[]) {
  const encoder=new TextEncoder()
  return new Response(new ReadableStream({start(controller){chunks.forEach((chunk)=>controller.enqueue(encoder.encode(chunk)));controller.close()}}),{status:200,headers:{'Content-Type':'text/event-stream'}})
}

describe('streamPost',()=>{
  afterEach(()=>vi.unstubAllGlobals())
  it('parses split meta delta done events and sends CSRF',async()=>{
    document.cookie='fund_csrf=test-csrf; path=/'
    const fetchMock=vi.fn().mockResolvedValue(streamResponse([
      'event: meta\r\ndata: {"messageId":"m1"}\r\n\r\nevent: del',
      'ta\ndata: {"content":"你"}\n\nevent: delta\ndata: {"content":"好"}\n\n',
      'event: done\ndata: {"status":"complete"}\n\n',
    ]))
    vi.stubGlobal('fetch',fetchMock)
    const events:{event:string;data:unknown}[]=[]
    await streamPost('/api/stream',{content:'test'},(event)=>events.push(event))
    expect(events.map((item)=>item.event)).toEqual(['meta','delta','delta','done'])
    expect(events[2]?.data).toEqual({content:'好'})
    const options=fetchMock.mock.calls[0]?.[1] as RequestInit
    expect(new Headers(options.headers).get('X-CSRF-Token')).toBe('test-csrf')
  })
  it('maps JSON error responses',async()=>{
    vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response(JSON.stringify({data:{code:'ai_unavailable',message:'尚未配置'}}),{status:503,headers:{'Content-Type':'application/json'}})))
    await expect(streamPost('/api/stream',{},()=>undefined)).rejects.toMatchObject({status:503,code:'ai_unavailable',message:'尚未配置'} satisfies Partial<ApiError>)
  })
})
