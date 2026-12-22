const http=require('node:http'), https=require('node:https'), fs=require('node:fs'), cp=require('node:child_process')
const {firefox}=require(require.resolve('@playwright/test',{paths:[process.cwd()]}))
const lab=process.env.LAB, host='staging.pwintthitdistribution.shop', origin='https://'+host
let step='init', browser
const {username,password,who,revoked}=JSON.parse(fs.readFileSync(0,'utf8'))
// CONNECT relay only. Firefox verifies the actual gateway certificate.
const server=http.createServer((req,res)=>res.writeHead(403).end())
server.on('connect',(req,socket,head)=>{
 if(req.url!==host+':443')return socket.destroy()
 const peer=require('node:net').connect(18443,'127.0.0.1',()=>{
  socket.write('HTTP/1.1 200 Connection Established\r\n\r\n')
  if(head.length)peer.write(head)
  socket.pipe(peer).pipe(socket)
 })
 socket.on('error',()=>peer.destroy()).on('close',()=>peer.destroy())
 peer.on('error',()=>socket.destroy()).on('close',()=>socket.destroy())
})
function check(ok,label){step=label;if(!ok)throw Error('check');console.log('PASS',label)}
async function run(){
 await new Promise(r=>server.listen(0,'127.0.0.1',r))
 step='launch'
 browser=await firefox.launchPersistentContext(process.env.TEST_PROFILE,{headless:true,httpCredentials:{username,password,origin},
  proxy:{server:'http://127.0.0.1:'+server.address().port},ignoreHTTPSErrors:false,
  firefoxUserPrefs:{'network.trr.mode':5,'security.enterprise_roots.enabled':false}})
 const page=await browser.newPage()
 page.on('response',r=>{if(r.url().includes('/auth/'))console.log('auth',new URL(r.url()).pathname,r.status())})
 const call=(path,data)=>page.evaluate(async ({path,data})=>{
  const r=await fetch('/api/v1'+path,data?{method:'POST',headers:{'Content-Type':'application/json','X-Pwint-Thit-Request':'1'},body:JSON.stringify(data)}:{})
  return [r.status,await r.json().catch(()=>null)]
 },{path,data})
 {
  await browser.clearCookies()
  step='page '+who
  await page.goto(origin+'/login')
  check((await call('/auth/login',{}))[0]===404,'legacy route disabled')
  check((await call('/auth/me'))[0]===401,'anonymous denied')
  step='request '+who
  const address=who+'@example.invalid'
  await page.getByLabel('Email address').fill(address)
  await page.getByRole('button',{name:'Send sign-in code'}).click()
  const field=page.getByLabel('6-digit verification code')
  await field.waitFor({timeout:12000})
  await page.reload()
  await field.waitFor({timeout:12000})
  step='mock receipt'
  const otp=cp.execFileSync('docker',['--context','colima-pwint-staging','exec','pwint-thit-tunnel-staging-mailbox-1','node','-e',
   "const s=require('net').connect('/tmp/synthetic.sock',()=>s.write(process.argv[1]));s.pipe(process.stdout)",address],
   {encoding:'utf8',timeout:5000,stdio:['ignore','pipe','ignore']})
  check(/^\d{6}$/.test(otp),'mock delivery '+who)
  step='verify '+who
  await field.fill(otp)
  await page.getByRole('button',{name:'Verify and sign in'}).click()
  await page.waitForURL(u=>u.pathname!='/login',{timeout:10000})
  await page.reload()
  const [status,me]=await call('/auth/me')
  check(status===200&&me.user.role===(who==='staff'?'STAFF_ADMIN':'SUPER_ADMIN'),'session after reload '+who)
  const cookie=(await browser.cookies()).find(c=>c.name==='pwint_session')
  check(cookie?.secure&&cookie.httpOnly&&['Strict','Lax'].includes(cookie.sameSite),'secure cookie')
  check((await call('/users'))[0]===(who==='staff'?403:200),'permissions '+who)
  for(const auth of [undefined, username+":"+revoked, "retired:"+revoked]){
  const denied=await new Promise((resolve,reject)=>{
   https.get({hostname:'127.0.0.1',port:18443,servername:host,ca:fs.readFileSync(lab+'/shared/ca.crt'),
    path:'/api/v1/auth/me',auth,headers:{Host:host,Cookie:'pwint_session='+cookie.value}},r=>{
     r.resume()
     resolve(r.statusCode===401&&r.headers['www-authenticate']?.startsWith('Basic '))
    }).on('error',reject)
  })
  check(denied,'live POS cookie blocked with missing or rejected gateway credentials')
  }
  const csrf=await page.evaluate(async()=> (await fetch('/api/v1/auth/logout',{method:'POST'})).status)
  check(csrf===403,'missing request header blocked ('+csrf+')')
  check((await call('/auth/me'))[0]===200,'session still active')
  if(who==='staff')check((await call('/pos/checkout',{}))[0]===403,'staff checkout denied')
  check((await call('/auth/logout',{}))[0]===204,'logout')
  check((await call('/auth/me'))[0]===401,'revocation')
 }
}
run().catch(e=>{console.error('FAIL',step,e.name,String(e.message).match(/(SEC_ERROR_[A-Z_]+|NS_ERROR_[A-Z_]+|SSL_ERROR_[A-Z_]+)/)?.[0]||'');process.exitCode=1}).finally(async()=>{if(browser)await browser.close();server.close();process.exit(process.exitCode||0)})
