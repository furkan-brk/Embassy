// Integration check on the isolated development stack only. An ephemeral
// Operator is attached for this process and removed in the finally block.
const {Wallet} = require('../../../contracts/node_modules/ethers');
const {execFileSync} = require('node:child_process');
const fs = require('node:fs');
const https = require('node:https');
const path = require('node:path');
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const {setTimeout: delay} = require('node:timers/promises');
const root = path.join(__dirname, '../../..');
const wallet = Wallet.createRandom();
const secret = crypto.randomBytes(32).toString('hex');
const ca = fs.readFileSync(path.join(__dirname,'../certs/ca.pem'));
const url = 'http://127.0.0.1:18443/api/v1/';
let jwt;
function restart(test) {
  const env={...process.env};
  if(test) env.LOCAL_WALLET=wallet.address;
  execFileSync('docker',['compose','--env-file','build/mcp-local/local.env','-f','dev/embassy/external-mcp/compose.yaml','up','-d','--force-recreate','--no-deps','node','panel'],{cwd:root,env,stdio:'inherit'});
}
async function ready(){
 for(let i=0;i<40;i++){
   try{if((await fetch(url+'setup/status')).ok)return;}catch{}
   await delay(1000);
 }
 throw Error('Panel unavailable');
}
async function post(endpoint,data) {
 const r=await fetch(url+endpoint,{method:'POST',redirect:'error',headers:{'content-type':'application/json',...(jwt?{authorization:'Bearer '+jwt}:{})},body:JSON.stringify(data)});
 if(!r.ok)throw Error(endpoint+' '+r.status+' '+(await r.text()).slice(0,220));
 return r.json();
}
function rpc(name,args={}){
 return new Promise((resolve,reject)=>{
  const req=https.request('https://127.0.0.1:18090/external/mcp',{method:'POST',ca,headers:{authorization:'Bearer '+secret,'X-Embassy-Client':'codex','Content-Type':'application/json',Accept:'application/json, text/event-stream'}},r=>{
   let out='';
   r.on('data',b=>out+=b);
   r.on('end',()=>{try{resolve(JSON.parse(out));}catch{reject(Error('Invalid MCP response '+r.statusCode));}});
  });
  req.on('error',reject);
  req.end(JSON.stringify({jsonrpc:'2.0',id:1,method:name?'tools/call':'tools/list',params:name?{name,arguments:args}:{}}));
 });
}
async function tool(name,args) {
 const r=await rpc(name,args);
 assert(!r.error && !r.result.isError,name+' '+(r.error?.message||r.result?.content[0].text));
 return r.result.content[0].text;
}
async function main(){
 restart(true);
 await ready();
 const nonce=await post('auth/nonce',{wallet:wallet.address});
 const verified=await post('auth/verify',{wallet:wallet.address,nonce:nonce.nonce,signature:await wallet.signMessage(nonce.message)});
 jwt=verified.token;
 const link=JSON.parse(await tool('embassy_connect'));
 const id=link.panelPath.split('?')[0].split('/').pop();
 const panel=(op,extra={})=>post('external-mcp',{id,code:link.code,op,...extra});
 const info=await panel('view');
 const grant=Object.keys(info.choices).find(k=>k.includes(':get_stock:'));
 assert(grant,'Expected get_stock in approved WMS catalog');
 const grants=['read','write',grant];
 const {message}=await panel('message',{grants});
 await panel('authorize',{grants,signature:await wallet.signMessage(message)});
 try{
  const {tools}=(await rpc()).result;
  console.log('Authorized tools:',tools.length);
  assert(!tools.some(t=>t.name==='embassy_report_approval_content'));
  assert.deepEqual(tools.filter(t=>t.name.startsWith('embassy_tool_')).map(t=>t.name),['embassy_tool_get_stock']);
  await tool('embassy_node_identity');
  const stock=await tool('embassy_tool_get_stock');
  assert(stock.length>10);
  const review=JSON.parse(await tool('embassy_node_update_settings',{model:'local-demo'}));
  await panel('reject',{id:review.id});
  assert.equal(JSON.parse(await tool('embassy_operation_status',{id:review.id})).status,'rejected');
  console.log('Wallet authorization, node identity, WMS read, review rejection OK');
 }finally{await panel('revoke');}
 assert.deepEqual((await rpc()).result.tools.map(t=>t.name),['embassy_connect']);
 console.log('Revocation OK');
}
main().finally(async()=>{restart(false);await ready();}).catch(e=>{console.error(e.message);process.exitCode=1});
