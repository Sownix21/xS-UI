import Http from './httputil'
export async function operation<T>(Action:string, payload:object={}) {
  const result=await Http.post<T>('api/operations',{ Action,...payload },{ headers:{'Content-Type':'application/json'} })
  return result.success ? result.obj : undefined
}
