/* ── 图标（lucide 风格，与原版面板一致的内联 SVG） ── */
const SVGP=(p)=>'<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">'+p+'</svg>';
const ICONS={
 dashboard:SVGP('<rect x="3" y="3" width="7" height="9" rx="1"/><rect x="14" y="3" width="7" height="5" rx="1"/><rect x="14" y="12" width="7" height="9" rx="1"/><rect x="3" y="16" width="7" height="5" rx="1"/>'),
 plug:SVGP('<path d="M12 22v-5"/><path d="M9 8V2m6 6V2"/><path d="M6 8h12v4a6 6 0 0 1-12 0Z"/>'),
 layers:SVGP('<path d="m12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.84Z"/><path d="m22 17.65-9.17 4.16a2 2 0 0 1-1.66 0L2 17.65"/><path d="m22 12.65-9.17 4.16a2 2 0 0 1-1.66 0L2 12.65"/>'),
 key:SVGP('<path d="m21 2-2 2"/><path d="m15.5 7.5 3 3L22 7l-3-3"/><path d="m15.5 7.5-9.11 9.11a5.5 5.5 0 1 1-7.778-7.778z" transform="translate(1.5 1.5) scale(.92)"/>'),
 settings:SVGP('<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>'),
 logout:SVGP('<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" x2="9" y1="12" y2="12"/>'),
 sun:SVGP('<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>'),
 moon:SVGP('<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>'),
 check:SVGP('<path d="M20 6 9 17l-5-5"/>'),
 alert:SVGP('<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4m0 4h.01"/>'),
 menu:SVGP('<line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="18" y2="18"/>'),
 plus:SVGP('<path d="M5 12h14M12 5v14"/>'),
 refresh:SVGP('<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>'),
 activity:SVGP('<path d="M22 12h-2.48a2 2 0 0 0-1.93 1.46l-2.35 8.36a.25.25 0 0 1-.48 0L9.24 2.18a.25.25 0 0 0-.48 0l-2.35 8.36A2 2 0 0 1 4.49 12H2"/>'),
 trash:SVGP('<path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2m3 0v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/>'),
 pencil:SVGP('<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/>'),
 book:SVGP('<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20"/>'),
 zap:SVGP('<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>'),
 list:SVGP('<line x1="8" x2="21" y1="6" y2="6"/><line x1="8" x2="21" y1="12" y2="12"/><line x1="8" x2="21" y1="18" y2="18"/><line x1="3" x2="3.01" y1="6" y2="6"/><line x1="3" x2="3.01" y1="12" y2="12"/><line x1="3" x2="3.01" y1="18" y2="18"/>'),
 copy:SVGP('<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>'),
};
document.querySelectorAll('[data-ic]').forEach(el=>{el.innerHTML=ICONS[el.dataset.ic]||''});

/* ── 主题 ── */
let THEME=localStorage.getItem('gw_theme')||'light';
function applyTheme(){
  document.documentElement.classList.toggle('dark',THEME==='dark');
  const ic=THEME==='dark'?ICONS.moon:ICONS.sun, lb=THEME==='dark'?'深色':'浅色';
  document.getElementById('themeIc').innerHTML=ic;document.getElementById('themeLabel').textContent=lb;
  document.getElementById('themeIcM').innerHTML=ic;document.getElementById('themeLabelM').textContent=lb;
}
function cycleTheme(){THEME=THEME==='dark'?'light':'dark';localStorage.setItem('gw_theme',THEME);applyTheme()}
applyTheme();

/* ── 基础工具 ── */
let PROVS=[],PMODS={},PLATS=[],CUR_PROV='',CUR_PM_PROV='',REMOTE=[];
const esc=PURE.esc;
function fmtTime(ts){return ts?new Date(ts*1000).toLocaleString('zh-CN',{hour12:false}):''}
// 大数单位自动转换：≥1亿 → X.XX 亿；≥1万 → X.X 万；其余原样
const fmtNum=PURE.fmtNum;
// 上游密钥「掩码 → 备注」映射缓存：日志里优先显示备注（如「谷歌邮箱」）
let KEYNOTE_MAP=null;
function maskKeyLikeGo(k){
  k=String(k||'');
  return k.length<=14?k:k.slice(0,8)+'...'+k.slice(-4);
}
async function ensureKeyNotes(){
  if(KEYNOTE_MAP)return KEYNOTE_MAP;
  KEYNOTE_MAP=new Map();
  try{
    const ps=await api('/admin/api/providers');
    (ps||[]).forEach(p=>{
      (p.keys||[]).forEach(k=>{
        if(k.note)KEYNOTE_MAP.set((p.name||'')+'|'+maskKeyLikeGo(k.key),k.note);
      });
    });
  }catch(e){}
  return KEYNOTE_MAP;
}
// 日志单元格：有备注显示备注，否则显示掩码
function upKeyLabel(provider,mask){
  const note=KEYNOTE_MAP&&KEYNOTE_MAP.get((provider||'')+'|'+(mask||''));
  return note||mask||'-';
}

// 生成速度：输出 tokens ÷ 耗时（秒）。
const tokSpeed=PURE.tokSpeed;
// 纯解码速度：输出 tokens ÷ (总耗时 - 首字时间)。ttft 缺省（非流式/旧数据）时退化为整体速度。
const decodeSpeed=PURE.decodeSpeed;
// 平均首字时间（仅统计有首字记录的流式请求）；无样本时显示 '-'
const avgTTFT=PURE.avgTTFT;
function openModal(id){document.getElementById(id).style.display='flex'}
// showGenericModal 渲染任意 HTML 到通用弹窗（诊断/批量探测结果等）
function showGenericModal(html){
  document.getElementById('mGenericBody').innerHTML=html;
  openModal('mGeneric');
}
function closeModal(id){document.getElementById(id).style.display='none'}
function toast(msg,err){
  const box=document.getElementById('toasts');
  const el=document.createElement('div');
  el.className='toast '+(err?'toast-err':'toast-ok');
  el.innerHTML='<span class="ic">'+(err?ICONS.alert:ICONS.check)+'</span><span>'+esc(msg)+'</span>';
  box.appendChild(el);
  setTimeout(()=>el.remove(),3200);
}
function confirmBox(title,msg,onOk){
  document.getElementById('cfTitle').textContent=title;
  document.getElementById('cfMsg').textContent=msg;
  const btn=document.getElementById('cfOkBtn');
  btn.className='btn btn-sm btn-danger';
  btn.onclick=()=>{closeModal('mConfirm');onOk()};
  openModal('mConfirm');
}
async function api(path,opts={}){
  const r=await fetch(path,Object.assign({headers:{'Content-Type':'application/json'}},opts));
  if(r.status===401){showLogin();throw new Error('未登录')}
  const j=await r.json().catch(()=>({}));
  if(!r.ok)throw new Error(j.error&&j.error.message||('HTTP '+r.status));
  return j;
}

/* ── 登录 ── */
function showLogin(){document.getElementById('loginPage').style.display='flex';document.getElementById('shell').style.display='none'}
function showApp(){document.getElementById('loginPage').style.display='none';document.getElementById('shell').style.display='block'}
async function doLogin(ev){
  if(ev)ev.preventDefault();
  const btn=document.getElementById('loginBtn');
  btn.disabled=true;btn.innerHTML='<span class="spin"></span>';
  try{
    await api('/admin/api/login',{method:'POST',body:JSON.stringify({password:document.getElementById('pw').value})});
    showApp();go('stats');
  }catch(e){toast(e.message,true)}
  btn.disabled=false;btn.textContent='登 录';
}
async function doLogout(){try{await api('/admin/api/logout',{method:'POST'})}catch(e){}showLogin()}
function toggleNav(){document.getElementById('sidebar').classList.toggle('open');document.getElementById('sideBackdrop').style.display=document.getElementById('sidebar').classList.contains('open')?'block':'none'}

function go(v){
  CURVIEW=v;
  document.querySelectorAll('.nav-link').forEach(a=>a.classList.toggle('active',a.dataset.v===v));
  document.querySelectorAll('.view').forEach(p=>p.classList.toggle('on',p.id==='v-'+v));
  if(window.innerWidth<1024){document.getElementById('sidebar').classList.remove('open');document.getElementById('sideBackdrop').style.display='none'}
  if(v==='stats')loadStats();
  if(v==='logs')loadLogs();
  if(v==='providers')loadProviders();
  if(v==='platforms')loadPlatforms();
  if(v==='keys')loadKeys();
  if(v==='settings')loadSettings();
  if(v==='guide')renderGuide();
}

/* ── 统计 ── */
let STATRANGE={preset:'today',from:'',to:''};  // 默认今天
function fmtLocalDay(d){return d.getFullYear()+'-'+String(d.getMonth()+1).padStart(2,'0')+'-'+String(d.getDate()).padStart(2,'0')}
// 预设范围 → 天数（含当天）。yesterday 特判为「仅昨天」。
const STAT_PRESET_DAYS={today:1,yesterday:1,'3d':3,'7d':7,'30d':30,'180d':180,'365d':365};
function statQuery(){
  if(STATRANGE.preset==='all')return'?range=all';
  if(STATRANGE.from&&STATRANGE.to)return'?from='+STATRANGE.from+'&to='+STATRANGE.to;
  const now=new Date();
  const day=86400000;
  if(STATRANGE.preset==='yesterday'){
    const y=new Date(now.getTime()-day);
    const t=fmtLocalDay(y);
    return'?from='+t+'&to='+t;
  }
  const days=STAT_PRESET_DAYS[STATRANGE.preset]||1;
  const past=new Date(now.getTime()-(days-1)*day);
  return'?from='+fmtLocalDay(past)+'&to='+fmtLocalDay(now);
}
let CURVIEW='stats';
document.getElementById('statPresets').addEventListener('click',e=>{
  const b=e.target.closest('button[data-p]');
  if(b)setStatPreset(b.dataset.p);
});
function setStatPreset(p){
  STATRANGE={preset:p,from:'',to:''};
  document.querySelectorAll('#statPresets button').forEach(b=>b.classList.toggle('on',b.dataset.p===p));
  document.getElementById('statFrom').value='';document.getElementById('statTo').value='';
  loadStats();
}
function applyStatRange(){
  const f=document.getElementById('statFrom').value,t=document.getElementById('statTo').value;
  if(!f||!t){toast('请先选择起止日期',true);return}
  if(f>t){toast('起始日期不能晚于结束日期',true);return}
  STATRANGE={preset:'custom',from:f,to:t};
  document.querySelectorAll('#statPresets button').forEach(b=>b.classList.remove('on'));
  loadStats();
}
async function loadStats(){
  const s=await api('/admin/api/stats'+statQuery());
  await ensureKeyNotes();
  const tick=document.getElementById('statTick');
  if(tick)tick.textContent='10s 自动刷新 · 更新于 '+new Date().toLocaleTimeString('zh-CN',{hour12:false});
  const t=s.totals;
  const rangeTxt=s.from&&s.to?(s.from===s.to?s.from:s.from+' ~ '+s.to):'';
  const card=(label,val,detail,title)=>`<div class="metric"><div class="metric-head"><span class="metric-label">${label}</span><span class="ic">${ICONS.activity}</span></div><div class="metric-value"${title?` title="${esc(title)}"`:''}>${val}</div><div class="metric-detail">${detail||''}</div></div>`;
  const creq=t.client_requests>0?t.client_requests:t.requests;
  const cfail=t.client_requests>0?t.client_errors:t.errors;
  const okReq=creq-cfail;
  const cacheRate=t.prompt_tokens>0?((t.cached_tokens||0)*100/t.prompt_tokens).toFixed(1)+'%':'—';
  const legacyHint=(s.legacy_rows>0)?' · 含 '+s.legacy_rows+' 行历史数据按尝试计':'';
  document.getElementById('statCards').innerHTML=
  card('请求数',creq,(creq!==t.requests?'尝试 '+fmtNum(t.requests)+' 次':'')+(rangeTxt?(creq!==t.requests?' · ':'')+rangeTxt:'')+legacyHint)+
    card('错误数',cfail,cfail?'成功率 '+(creq?Math.round(okReq*100/creq):0)+'%':'无失败')+
    card('输入 tokens',fmtNum(t.prompt_tokens),'原「提示 tokens」',t.prompt_tokens)+
    card('输出 tokens',fmtNum(t.completion_tokens),'原「补全 tokens」',t.completion_tokens)+
    card('总 tokens',fmtNum(t.total_tokens!=null?t.total_tokens:(t.prompt_tokens+t.completion_tokens)),'输入 + 输出',t.total_tokens!=null?t.total_tokens:(t.prompt_tokens+t.completion_tokens))+
    card('平均缓存率',cacheRate,'缓存命中 '+fmtNum(t.cached_tokens||0)+' / 输入 '+fmtNum(t.prompt_tokens))+
    card('费用 (USD)',PURE.fmtUSD(t.cost_micros||0),'按模型定价累计（未定价记 0）');
  document.querySelector('#statTable tbody').innerHTML=(s.rows||[]).sort((a,b)=>a.day<b.day?1:-1).map(r=>`<tr>
    <td class="muted-xs">${esc(r.day)}</td><td>${esc(r.provider_id)}</td><td>${esc(r.model)}</td>
    <td title="${r.client_requests!=null?'尝试 '+r.requests+' 次（含密钥轮换与失败重试）':'历史数据：按尝试次数显示（共 '+r.requests+' 次）'}">${r.client_requests!=null?r.client_requests:r.requests}</td>
    <td title="尝试级错误 ${r.errors} 次">${(r.client_errors!=null?r.client_errors:r.errors)?`<span class="badge badge-err">${r.client_errors!=null?r.client_errors:r.errors}</span>`:'<span class="badge badge-ok">0</span>'}</td>
    <td title="${r.prompt_tokens}">${fmtNum(r.prompt_tokens)}</td><td title="${r.completion_tokens}">${fmtNum(r.completion_tokens)}</td><td title="${r.cached_tokens||0}">${fmtNum(r.cached_tokens||0)}</td>
    <td class="price-tag" title="${r.cost_micros||0} micro USD">${PURE.fmtUSD(r.cost_micros||0)}</td>
    <td>${r.requests?Math.round(r.latency_ms_sum/r.requests)+' ms':'-'}</td>
    <td>${avgTTFT(r.ttft_ms_sum,r.ttft_n)}</td>
    <td title="解码耗时 = 累计耗时 ${((r.latency_ms_sum||0)/1000).toFixed(1)}s − 首字 ${((r.ttft_ms_sum||0)/1000).toFixed(1)}s">${decodeSpeed(r.completion_tokens,r.latency_ms_sum,r.ttft_ms_sum)}</td></tr>`).join('')
    ||'<tr><td colspan="12"><div class="empty">该范围内暂无请求</div></td></tr>';
  const statLogs=(s.logs||[]).slice().reverse();
  window.STATLOGS=statLogs;
  document.querySelector('#logTable tbody').innerHTML=statLogs.map(l=>`<tr>
    <td>${fmtTime(l.time)}</td><td>${esc(l.key_note||'-')}</td><td>${esc(l.model)}</td>
    <td>${esc(l.provider||'-')}</td><td>${esc(l.upstream_model||'-')}</td><td class="muted-xs" title="${esc(l.upstream_key||'')}">${esc(upKeyLabel(l.provider,l.upstream_key))}</td><td>${l.latency_ms} ms</td>
    <td>${l.ttft_ms?l.ttft_ms+' ms':'-'}</td>
    <td>${decodeSpeed(l.completion_tokens,l.latency_ms,l.ttft_ms)}</td>
    <td>${l.prompt_tokens||0} / ${l.completion_tokens||0}</td>
    <td>${statusBadge(l,'STATLOGS')}</td></tr>`).join('')
    ||'<tr><td colspan="11"><div class="empty">该范围内暂无请求日志</div></td></tr>';
}
async function probeAll(){
  document.getElementById('probeResult').innerHTML='<span class="muted-xs">探测中...</span>';
  try{
    const res=await api('/admin/api/probe',{method:'POST'});
    document.getElementById('probeResult').innerHTML=res.map(p=>{
      const keys=(p.keys||[]).map(k=>`<span class="badge ${k.ok?'badge-ok':'badge-err'}" title="${esc(k.key)}${k.error?'：'+esc(k.error):''}">${esc(k.key)}${k.ok?' ✓ '+k.models+'模型 '+k.latency_ms+'ms':' ✗ 失败'}</span>`).join(' ');
      return `<div style="margin-bottom:4px"><b style="font-size:12px">${esc(p.name)}</b>　${keys||'<span class="badge badge-warn">无密钥</span>'}</div>`;
    }).join('');
  }catch(e){toast(e.message,true)}
}

/* ── 供应商 ── */
async function toggleProvider(id){
  const p=PROVS.find(x=>x.id===id);
  if(!p)return;
  const next=!p.enabled;
  confirmBox(
    next?'启用供应商':'停用供应商',
    next
      ?'启用后「'+p.name+'」恢复参与平台模型调用。确认启用？'
      :'停用后「'+p.name+'」不再参与任何调用，引用它的平台模型成员会自动故障转移到其他供应商。确认停用？',
    async()=>{
      try{
        await api('/admin/api/providers/'+id+'/status',{method:'POST',body:JSON.stringify({enabled:next})});
        toast(next?'已启用':'已停用');
        loadProviders();
      }catch(e){toast(e.message,true)}
    }
  );
}
async function loadProviders(){
  PROVS=await api('/admin/api/providers');
  KEYNOTE_MAP=null; // 密钥备注可能变化，下次日志渲染重新构建
  document.querySelector('#provTable tbody').innerHTML=PROVS.map(p=>`<tr>
    <td><input type="checkbox" class="prov-sel" data-id="${esc(p.id)}" onchange="provUpdateSelHint()"></td>
    <td><b>${esc(p.name)}</b>${p.note?`<div class="muted-xs">${esc(p.note)}</div>`:''}</td>
    <td><span class="badge badge-muted">${esc(p.kind)}</span></td>
    <td class="muted-xs">${esc(p.base_url)}${p.proxy?`<div style="margin-top:4px"><span class="badge badge-ok" title="上游调用经此代理转发">代理 ${esc(p.proxy)}</span></div>`:''}</td>
    <td>${p.model_count}</td>
    <td><span class="badge ${p.enabled?'badge-ok':'badge-muted'}" style="cursor:pointer" title="${p.enabled?'点击停用':'点击启用'}" onclick="toggleProvider('${p.id}')">${p.enabled?'启用':'停用'}</span>
      ${p.exhausted_left?`<span class="badge badge-err" title="上游 402 额度耗尽，${fmtDur(p.exhausted_left)}后自动重试">额度耗尽</span>`:''}
      ${p.breaker_left?`<span class="badge badge-warn" title="连续失败熔断，${fmtDur(p.breaker_left)}后自动恢复">熔断中</span>`:''}</td>
    <td>
      <button class="btn btn-outline btn-sm" onclick="fetchRemote('${p.id}')">获取模型列表</button>
      <button class="btn btn-outline btn-sm" onclick="showPModels('${p.id}')">模型 ${p.model_count}</button>
      <button class="btn btn-outline btn-sm" onclick="showKeys('${p.id}')">密钥 ${p.key_count}</button>
      ${(p.exhausted_left||p.breaker_left)?`<button class="btn btn-outline btn-sm" onclick="recoverProvider('${p.id}')">恢复</button>`:''}
      <button class="btn btn-outline btn-sm" onclick="diagnoseProvider('${p.id}','${esc(p.name)}')">诊断</button>
      <button class="btn btn-outline btn-sm btn-icon" title="编辑" onclick="openProviderModal('${p.id}')"><span class="ic">${ICONS.pencil}</span></button>
      <button class="btn btn-danger btn-sm btn-icon" title="删除" onclick="delProvider('${p.id}','${esc(p.name)}')"><span class="ic">${ICONS.trash}</span></button>
    </td></tr>`).join('')
    ||'<tr><td colspan="7"><div class="empty">还没有供应商，点右上角「新增供应商」</div></td></tr>';
  loadProviderHealth();
}

// ── 供应商健康看板 ──
async function loadProviderHealth(){
  try{
    const d=await api('/admin/api/providers/health');
    const wm=d.window_minutes||60;
    document.getElementById('provHealthWindow').textContent='· 近 '+wm+' 分钟';
    const card=p=>{
      const rate=p.success_rate==null?'—':(Math.round(p.success_rate*10)/10)+'%';
      const rateCls=p.success_rate==null?'badge-muted':(p.success_rate>=99?'badge-ok':(p.success_rate>=90?'badge-warn':'badge-err'));
      const flags=[
        p.exhausted_sec?`<span class="badge badge-err" title="额度耗尽">额度耗尽</span>`:'',
        p.breaker_sec?`<span class="badge badge-warn" title="熔断中">熔断</span>`:'',
        p.cooling_keys?`<span class="badge badge-warn" title="${p.cooling_keys} 把 key 冷却中">冷却 ${p.cooling_keys}</span>`:'',
        p.enabled?'':`<span class="badge badge-muted">已停用</span>`,
      ].join(' ');
      return `<div class="metric" style="min-width:200px;flex:1">
        <div class="metric-head"><span class="metric-label">${esc(p.name)}</span></div>
        <div class="metric-value" style="font-size:15px">
          <span class="badge ${rateCls}">${rate}</span>
          <span class="muted-xs" style="margin-left:6px">${p.calls} 次</span>
        </div>
        <div class="metric-detail">
          key ${p.enabled_keys}/${p.key_count} · 并发 ${p.inflight} · 失败 ${p.errors}
          ${flags?`<div style="margin-top:4px">${flags}</div>`:''}
          ${p.last_error?`<div style="margin-top:4px;color:var(--err-fg)" title="${esc(p.last_error)}">${esc(p.last_error.slice(0,60))}</div>`:''}
        </div></div>`;
    };
    document.getElementById('provHealthCards').innerHTML=(d.providers||[]).map(card).join('')||'<span class="muted-xs">暂无供应商</span>';
  }catch(e){
    document.getElementById('provHealthCards').innerHTML='<span class="muted-xs">加载失败: '+esc(e.message)+'</span>';
  }
}

// ── 供应商批量操作 ──
function provSelectedIds(){
  return Array.from(document.querySelectorAll('.prov-sel:checked')).map(x=>x.dataset.id);
}
function provToggleAll(on){
  document.querySelectorAll('.prov-sel').forEach(x=>x.checked=on);
  provUpdateSelHint();
}
function provUpdateSelHint(){
  const n=provSelectedIds().length;
  document.getElementById('provBatchHint').textContent=n?('已选 '+n+' 个'):'';
}
async function provBatch(enabled){
  const ids=provSelectedIds();
  if(!ids.length){toast('请先勾选供应商',true);return}
  try{
    const r=await api('/admin/api/providers/batch',{method:'POST',body:JSON.stringify({ids,enabled})});
    toast((enabled?'已启用 ':'已停用 ')+(r.updated||ids.length)+' 个');
    await loadProviders();
  }catch(e){toast(e.message,true)}
}
async function provBatchProbe(){
  const ids=provSelectedIds();
  const targets=ids.length?PROVS.filter(p=>ids.includes(p.id)):PROVS;
  if(!targets.length){toast('没有可探测的供应商',true);return}
  toast('开始批量探测 '+targets.length+' 个供应商...');
  const rows=[];
  for(const p of targets){
    try{
      const r=await api('/admin/api/providers/'+p.id+'/diagnose',{method:'POST'});
      const last=r.steps&&r.steps.length?r.steps[r.steps.length-1]:{};
      rows.push({name:p.name,ok:!!r.ok,detail:r.ok?'可达':(r.hint||last.detail||'失败')});
    }catch(e){rows.push({name:p.name,ok:false,detail:e.message})}
  }
  const okN=rows.filter(r=>r.ok).length;
  const html='<div class="modal-title">批量探测结果</div>'
    +'<p class="modal-msg">成功 '+okN+' / 失败 '+(rows.length-okN)+'</p>'
    +'<div class="mlist" style="max-height:50vh"><table style="width:100%"><thead><tr><th>供应商</th><th>结果</th><th>详情</th></tr></thead><tbody>'
    +rows.map(r=>`<tr><td>${esc(r.name)}</td><td><span class="badge ${r.ok?'badge-ok':'badge-err'}">${r.ok?'可达':'失败'}</span></td><td class="muted-xs">${esc(r.detail)}</td></tr>`).join('')
    +'</tbody></table></div><div class="modal-foot"><button class="btn btn-secondary btn-sm" onclick="closeModal(\'mGeneric\')">关闭</button></div>';
  showGenericModal(html);
}

// ── 连通性诊断 ──
async function diagnoseProvider(id,name){
  showGenericModal('<div class="modal-title">连通性诊断 · '+esc(name)+'</div><div class="mlist" style="max-height:50vh;padding:14px"><span class="muted-xs">探测中...</span></div>');
  try{
    const r=await api('/admin/api/providers/'+id+'/diagnose',{method:'POST'});
    const stepRow=s=>`<tr><td>${esc(s.name)}</td><td><span class="badge ${s.ok?'badge-ok':'badge-err'}">${s.ok?'通过':'失败'}</span></td><td class="muted-xs">${esc(s.detail||'')}</td><td class="muted-xs">${s.latency_ms||0} ms</td></tr>`;
    let html='<div class="modal-title">连通性诊断 · '+esc(name)+'</div>';
    html+='<p class="modal-msg">'+(r.ok?'<span class="badge badge-ok">全部通过</span>':'<span class="badge badge-err">存在问题</span>')+'</p>';
    html+='<div class="mlist" style="max-height:50vh"><table style="width:100%"><thead><tr><th>步骤</th><th>结果</th><th>详情</th><th>耗时</th></tr></thead><tbody>'
      +(r.steps||[]).map(stepRow).join('')+'</tbody></table></div>';
    if(r.hint)html+='<div class="card" style="margin-top:12px;padding:12px;background:var(--warn-bg)"><b>诊断建议：</b>'+esc(r.hint)+'</div>';
    html+='<div class="modal-foot"><button class="btn btn-secondary btn-sm" onclick="closeModal(\'mGeneric\')">关闭</button></div>';
    showGenericModal(html);
  }catch(e){toast('诊断失败: '+e.message,true)}
}
// 解析「Header: 值」文本为请求头对象；忽略空行/无冒号行，名称去空白。
const parseHeaders=PURE.parseHeaders;
// 供应商弹窗内的密钥明细草稿（新建/编辑共用，保存时随供应商一起提交）
let PROVKEYDRAFT=[];
function renderProvKeys(){
  const head=`<div class="mitem" style="color:var(--muted-fg);font-size:11px;padding-bottom:2px">
    <span style="width:18px;text-align:center">启</span>
    <span class="nm" style="color:var(--muted-fg)">密钥</span>
    <span class="caps" style="margin-left:auto;display:flex;gap:6px;align-items:center;text-align:center">
      <span style="width:110px">备注</span>
      <span style="width:56px">权重</span>
      <span style="width:56px">优先级</span>
      <span style="width:64px">最大并发</span>
      <span style="width:56px">限流次数</span>
      <span style="width:56px">窗口(秒)</span>
      <span style="width:78px">24h 调用</span>
      <span style="width:30px">删除</span>
    </span>
  </div>`;
  document.getElementById('provKeyList').innerHTML=head+PROVKEYDRAFT.map((k,i)=>`
    <div class="mitem">
      <input type="checkbox" ${k.disabled?'':'checked'} title="启用" onchange="updProvKey(${i},'disabled',!this.checked)">
      <span class="nm mono" title="${esc(k.key)}">${esc(k.key.length>16?k.key.slice(0,10)+'…'+k.key.slice(-4):k.key)}</span>
      <span class="caps" style="margin-left:auto;display:flex;gap:6px;align-items:center">
        <input class="input input-sm" style="width:110px" value="${esc(k.note||'')}" placeholder="备注" onchange="updProvKey(${i},'note',this.value)">
        <input class="input input-sm" style="width:56px" type="number" min="1" value="${k.weight||1}" title="权重" onchange="updProvKey(${i},'weight',this.value)">
        <input class="input input-sm" style="width:56px" type="number" value="${k.priority||0}" title="优先级：数字小者优先" onchange="updProvKey(${i},'priority',this.value)">
        <input class="input input-sm" style="width:64px" type="number" min="0" value="${k.max_inflight||0}" title="最大并发（0=不限）" onchange="updProvKey(${i},'max_inflight',this.value)">
        <input class="input input-sm" style="width:56px" type="number" min="0" value="${k.rate_limit||0}" title="时间窗内最多请求次数（0=不限）" onchange="updProvKey(${i},'rate_limit',this.value)">
        <input class="input input-sm" style="width:56px" type="number" min="0" value="${k.rate_window_sec||0}" title="时间窗长度（秒）" onchange="updProvKey(${i},'rate_window_sec',this.value)">
        <button class="btn btn-danger btn-sm btn-icon" title="移除" onclick="delProvKeyRow(${i})"><span class="ic">${ICONS.trash}</span></button>
      </span>
    </div>`).join('')||'<div style="padding:14px" class="muted-xs">还没有密钥，请在上方添加</div>';
}
function updProvKey(i,field,val){
  const k=PROVKEYDRAFT[i];
  if(!k)return;
  if(field==='disabled'){k.disabled=!!val;return}
  if(field==='note'){k.note=val;return}
  const n=+val||0;
  k[field]=field==='weight'?Math.max(1,n):field==='priority'?n:Math.max(0,n);
}
function addProvKeyRow(){
  const v=document.getElementById('newProvKeyVal').value.trim();
  if(!v){toast('请输入 API Key',true);return}
  if(PROVKEYDRAFT.some(k=>k.key===v)){toast('该密钥已在列表中',true);return}
  PROVKEYDRAFT.push({key:v,note:document.getElementById('newProvKeyNote').value.trim(),weight:1,priority:0,max_inflight:3,rate_limit:0,rate_window_sec:0,disabled:false});
  document.getElementById('newProvKeyVal').value='';
  document.getElementById('newProvKeyNote').value='';
  renderProvKeys();
}
function delProvKeyRow(i){
  PROVKEYDRAFT.splice(i,1);
  renderProvKeys();
}
function collectProvKeys(){return PURE.normalizeKeys(PROVKEYDRAFT)}
function openProviderModal(id){
  const p=PROVS.find(x=>x.id===id)||{};
  document.getElementById('mProviderTitle').textContent=id?'编辑供应商':'新增供应商';
  document.getElementById('fProvName').value=p.name||'';
  document.getElementById('fProvURL').value=p.base_url||'';
  document.getElementById('fProvProxy').value=p.proxy||'';
  const mh=p.models_headers||{};
  document.getElementById('fProvModelsHeaders').value=Object.keys(mh).map(k=>k+': '+mh[k]).join('\n');
  document.getElementById('fProvFirstByte').value=p.first_byte_timeout_sec||'';
  document.getElementById('fProvStall').value=p.stall_timeout_sec||'';
  document.getElementById('fProvRetries').value=p.timeout_retries||'';
  document.getElementById('fProvKeyStrategy').value=p.key_strategy||'round-robin';
  document.getElementById('fProvKeySticky').value=p.key_sticky_limit||0;
  document.getElementById('fProvKeyRetry').value=p.key_max_retry||5;
  const keys=(p.keys&&p.keys.length)?p.keys:(p.api_key?[{key:p.api_key}]:[]);
  PROVKEYDRAFT=keys.map(k=>({key:k.key,note:k.note||'',weight:k.weight||1,priority:k.priority||0,max_inflight:k.max_inflight||0,rate_limit:k.rate_limit||0,rate_window_sec:k.rate_window_sec||0,disabled:!!k.disabled}));
  document.getElementById('newProvKeyVal').value='';
  document.getElementById('newProvKeyNote').value='';
  renderProvKeys();
  document.getElementById('fProvNote').value=p.note||'';
  document.getElementById('mProvider').dataset.id=id||'';
  openModal('mProvider');
}
async function saveProvider(){
  const id=document.getElementById('mProvider').dataset.id;
  // 输入框里还没点「添加」的 key 一并收下，避免误丢
  const pend=document.getElementById('newProvKeyVal').value.trim();
  if(pend&&!PROVKEYDRAFT.some(k=>k.key===pend)){
    PROVKEYDRAFT.push({key:pend,note:document.getElementById('newProvKeyNote').value.trim(),weight:1,priority:0,max_inflight:3,rate_limit:0,rate_window_sec:0,disabled:false});
  }
  const keys=collectProvKeys();
  if(!keys.length){toast('至少需要一把 API Key',true);return}
  const body={name:document.getElementById('fProvName').value.trim(),base_url:document.getElementById('fProvURL').value.trim(),proxy:document.getElementById('fProvProxy').value.trim(),first_byte_timeout_sec:+document.getElementById('fProvFirstByte').value||0,stall_timeout_sec:+document.getElementById('fProvStall').value||0,timeout_retries:(document.getElementById('fProvRetries').value===''?0:+document.getElementById('fProvRetries').value),key_strategy:document.getElementById('fProvKeyStrategy').value,key_sticky_limit:Math.max(0,+document.getElementById('fProvKeySticky').value||0),key_max_retry:Math.min(20,Math.max(1,+document.getElementById('fProvKeyRetry').value||5)),models_headers:parseHeaders(document.getElementById('fProvModelsHeaders').value),keys,note:document.getElementById('fProvNote').value.trim(),kind:'openai-compat',enabled:true};
  if(!body.name||!body.base_url){toast('名称与 Base URL 必填',true);return}
  try{
    if(id){await api('/admin/api/providers/'+id,{method:'PUT',body:JSON.stringify(body)})}
    else{await api('/admin/api/providers',{method:'POST',body:JSON.stringify(body)})}
    closeModal('mProvider');toast('已保存');loadProviders();
  }catch(e){toast(e.message,true)}
}
function delProvider(id,name){
  confirmBox('删除供应商','确认删除「'+name+'」？其模型与平台模型成员引用将一并移除。',async()=>{
    try{await api('/admin/api/providers/'+id,{method:'DELETE'});toast('已删除');loadProviders()}catch(e){toast(e.message,true)}
  });
}
async function fetchRemote(id){
  CUR_PROV=id;
  const p=PROVS.find(x=>x.id===id);
  document.getElementById('mRemoteProv').textContent='· '+(p?p.name:'');
  document.getElementById('remoteList').innerHTML='<div style="padding:14px" class="muted-xs">拉取中...</div>';
  openModal('mRemote');
  try{
    REMOTE=await api('/admin/api/providers/'+id+'/models/remote');
    renderRemote();
  }catch(e){document.getElementById('remoteList').innerHTML='<div style="padding:14px" class="muted-xs">拉取失败：'+esc(e.message)+'</div>'}
}
const CAP_LABEL={chat:'对话',tools:'工具',reasoning:'推理',vision:'视觉',other:'非对话'};
function renderRemote(){
  document.getElementById('remoteList').innerHTML=REMOTE.map((m,i)=>{
    const dis=m.caps.includes('other');
    return `<label class="mitem"><input type="checkbox" data-i="${i}" ${dis?'':(m.imported?'checked disabled':'checked')} onchange="updateRemoteCount()">
      <span class="nm">${esc(m.id)}</span>
      ${m.imported?'<span class="badge badge-muted">已导入</span>':''}
      <span class="caps">${m.caps.map(c=>`<span class="badge ${c==='other'?'badge-warn':'badge-muted'}">${CAP_LABEL[c]||c}</span>`).join('')}</span></label>`;
  }).join('')||'<div style="padding:14px" class="muted-xs">上游未返回任何模型</div>';
  updateRemoteCount();
}
// 可勾选的复选框（排除禁用项：已导入 / 非对话）
function selectableRemoteCbs(){
  return [...document.querySelectorAll('#remoteList input[type=checkbox]')].filter(cb=>!cb.disabled);
}
function updateRemoteCount(){
  const el=document.getElementById('remoteSelCount');
  if(!el)return;
  const cbs=selectableRemoteCbs();
  const sel=cbs.filter(cb=>cb.checked).length;
  el.textContent=cbs.length?`已选 ${sel} / ${cbs.length}`:'';
}
function selectChatModels(){
  document.querySelectorAll('#remoteList input[type=checkbox]').forEach(cb=>{
    if(cb.disabled)return;
    cb.checked=!REMOTE[+cb.dataset.i].caps.includes('other');
  });
  updateRemoteCount();
}
function selectAllModels(){
  selectableRemoteCbs().forEach(cb=>cb.checked=true);
  updateRemoteCount();
}
function invertModelSelection(){
  selectableRemoteCbs().forEach(cb=>cb.checked=!cb.checked);
  updateRemoteCount();
}
async function importModels(){
  const ids=[];
  document.querySelectorAll('#remoteList input[type=checkbox]:checked').forEach(cb=>{
    const m=REMOTE[+cb.dataset.i];
    if(m&&!m.imported)ids.push(m.id);
  });
  if(!ids.length){toast('没有新选中的模型',true);return}
  try{
    const r=await api('/admin/api/providers/'+CUR_PROV+'/models/import',{method:'POST',body:JSON.stringify({models:ids})});
    toast('已导入 '+r.imported+' 个模型');
    closeModal('mRemote');loadProviders();
  }catch(e){toast(e.message,true)}
}
async function showPModels(id){
  CUR_PM_PROV=id;
  const p=PROVS.find(x=>x.id===id);
  document.getElementById('mPModelsProv').textContent='· '+(p?p.name:'');
  const list=await api('/admin/api/providers/'+id+'/models');
  document.getElementById('pmodelList').innerHTML=list.map(m=>`
    <div class="mitem">
      <input type="checkbox" ${m.enabled?'checked':''} onchange="togglePModel('${m.id}',this.checked)">
      <span class="nm">${esc(m.model)}</span>
      <span class="muted-xs">${(m.caps||[]).map(c=>CAP_LABEL[c]||c).join(' / ')}</span>
      <span class="muted-xs" style="margin-left:6px">${(m.used_by||[]).length?'用于：'+esc(m.used_by.join('、')):'未被引用'}</span>
      <span class="caps">
        <button class="btn btn-outline btn-sm btn-icon" title="设置定价（USD / 百万 tokens）" onclick="openPricingModal('${esc(m.id)}')"><span class="ic">${ICONS.pencil}</span></button>
        <button class="btn btn-danger btn-sm btn-icon" title="删除" onclick="delPModel('${m.id}')"><span class="ic">${ICONS.trash}</span></button>
      </span>
    </div>`).join('')||'<div style="padding:14px" class="muted-xs">尚未导入模型，请先「获取模型列表」</div>';
  openModal('mPModels');
}
async function openPricingModal(id){
  const list=await api('/admin/api/providers/'+(CUR_PM_PROV||'')+'/models');
  const m=list.find(x=>x.id===id);
  if(!m)return toast('模型不存在',true);
  const p=m.pricing||{};
  const html=`<p class="muted-xs" style="margin:0 0 12px">定价单位：<b>美元 / 百万 tokens</b>，留空或 0 = 未定价（费用记 0）。缓存输入价留空则按输入价计。</p>
    <div class="grid" style="grid-template-columns:1fr 1fr;gap:0 12px">
      <div class="form-row"><label class="label">模型</label><input class="input" value="${esc(m.model)}" disabled></div>
      <div class="form-row"><label class="label">缓存输入价 (USD/M)</label><input id="fPriceCached" class="input input-sm" type="number" min="0" step="0.0001" value="${esc(PURE.microsToPrice(p.cached_input_price))}"></div>
      <div class="form-row"><label class="label">输入价 (USD/M)</label><input id="fPriceInput" class="input input-sm" type="number" min="0" step="0.0001" value="${esc(PURE.microsToPrice(p.input_price))}"></div>
      <div class="form-row"><label class="label">输出价 (USD/M)</label><input id="fPriceOutput" class="input input-sm" type="number" min="0" step="0.0001" value="${esc(PURE.microsToPrice(p.output_price))}"></div>
    </div>
    <div class="modal-foot">
      <button class="btn btn-secondary btn-sm" onclick="closeModal('mGeneric')">取消</button>
      <button class="btn btn-sm" onclick="savePricing('${esc(m.id)}')">保存定价</button>
    </div>`;
  showGenericModal(html);
}
async function savePricing(id){
  const body={pricing:{
    input_price:PURE.priceToMicros(document.getElementById('fPriceInput').value),
    output_price:PURE.priceToMicros(document.getElementById('fPriceOutput').value),
    cached_input_price:PURE.priceToMicros(document.getElementById('fPriceCached').value),
  }};
  try{
    await api('/admin/api/provider-models/'+id,{method:'PUT',body:JSON.stringify(body)});
    closeModal('mGeneric');toast('定价已保存');
    if(CUR_PM_PROV)showPModels(CUR_PM_PROV);
  }catch(e){toast(e.message,true)}
}
async function togglePModel(id,en){
  try{await api('/admin/api/provider-models/'+id,{method:'PUT',body:JSON.stringify({enabled:en})});if(CUR_PM_PROV)showPModels(CUR_PM_PROV)}catch(e){toast(e.message,true)}
}
function delPModel(id){
  confirmBox('删除供应商模型','确认删除？平台模型中的成员引用将一并移除。',async()=>{
    try{await api('/admin/api/provider-models/'+id,{method:'DELETE'});toast('已删除');if(CUR_PM_PROV)showPModels(CUR_PM_PROV);loadProviders()}catch(e){toast(e.message,true)}
  });
}

/* ── 供应商密钥池 ── */
async function showKeys(id){
  CUR_PROV=id;
  const p=PROVS.find(x=>x.id===id);
  document.getElementById('mKeysProv').textContent='· '+(p?p.name:'');
  await renderKeys();
  openModal('mKeys');
}
async function renderKeys(){
  const list=await api('/admin/api/providers/'+CUR_PROV+'/keys');
  const head=`<div class="mitem" style="color:var(--muted,#6b7280);font-size:11px;padding-bottom:2px">
    <span style="width:18px;text-align:center">启</span>
    <span class="nm" style="color:var(--muted,#6b7280)">密钥</span>
    <span class="caps" style="margin-left:auto;display:flex;gap:6px;align-items:center;text-align:center">
      <span style="width:110px">备注</span>
      <span style="width:56px">权重</span>
      <span style="width:56px">优先级</span>
      <span style="width:64px">最大并发</span>
      <span style="width:56px">限流次数</span>
      <span style="width:56px">窗口(秒)</span>
      <span style="width:78px">24h 调用</span>
      <span style="width:30px">删除</span>
    </span>
  </div>`;
  document.getElementById('keyList').innerHTML=head+list.map(k=>`
    <div class="mitem">
      <input type="checkbox" ${k.disabled?'':'checked'} title="启用" onchange="updKey('${esc(k.key)}',{disabled:!this.checked})">
      <span class="nm mono" title="${esc(k.key)}">${esc(k.key.length>16?k.key.slice(0,10)+'…'+k.key.slice(-4):k.key)}</span>
      ${k.cooldown_left>0?`<span class="badge badge-warn">冷却 ${k.cooldown_left}s</span>`:''}
      ${k.inflight>0?`<span class="badge badge-muted">并发 ${k.inflight}${k.max_inflight?'/'+k.max_inflight:''}</span>`:(k.max_inflight?`<span class="badge badge-muted">并发 0/${k.max_inflight}</span>`:'')}
      <span class="caps" style="margin-left:auto;display:flex;gap:6px;align-items:center">
        <input class="input input-sm" style="width:110px" value="${esc(k.note||'')}" placeholder="备注" onchange="updKey('${esc(k.key)}',{note:this.value})">
        <input class="input input-sm" style="width:56px" type="number" min="1" value="${k.weight||1}" title="权重" onchange="updKey('${esc(k.key)}',{weight:+this.value||1})">
        <input class="input input-sm" style="width:56px" type="number" value="${k.priority||0}" title="优先级：数字小者优先，分组故障转移（同组内才按策略分流）" onchange="updKey('${esc(k.key)}',{priority:+this.value||0})">
        <input class="input input-sm" style="width:64px" type="number" min="0" value="${k.max_inflight||0}" title="最大并发（0=不限）：同时处理的上限，满载自动跳下一把 key" onchange="updKey('${esc(k.key)}',{max_inflight:Math.max(0,+this.value||0)})">
        <input class="input input-sm" style="width:56px" type="number" min="0" value="${k.rate_limit||0}" title="时间窗内最多请求次数（0=不限）" onchange="updKey('${esc(k.key)}',{rate_limit:Math.max(0,+this.value||0)})">
        <input class="input input-sm" style="width:56px" type="number" min="0" value="${k.rate_window_sec||0}" title="时间窗长度（秒），与左边的次数配合" onchange="updKey('${esc(k.key)}',{rate_window_sec:Math.max(0,+this.value||0)})">
        <span class="muted-xs" style="width:78px;text-align:center;cursor:pointer;text-decoration:underline dotted" title="近 24h：总调用 / 成功 / 失败（点击查看日志）" onclick="logFilterByKey('${esc(k.key)}','${CUR_PROV}')">${k.calls_24h||0} / ${k.ok_24h||0} / ${k.err_24h||0}</span>
        <button class="btn btn-danger btn-sm btn-icon" title="删除" onclick="delProviderKey('${esc(k.key)}')"><span class="ic">${ICONS.trash}</span></button>
      </span>
    </div>`).join('')||'<div style="padding:14px" class="muted-xs">尚无密钥，请在上方添加</div>';
}
async function addProviderKey(){
  const key=document.getElementById('newKeyVal').value.trim();
  if(!key){toast('请输入密钥',true);return}
  try{
    await api('/admin/api/providers/'+CUR_PROV+'/keys',{method:'POST',body:JSON.stringify({key,note:document.getElementById('newKeyNote').value.trim(),max_inflight:3})});
    document.getElementById('newKeyVal').value='';document.getElementById('newKeyNote').value='';
    toast('已添加（默认最大并发 3，可在下方调整）');await renderKeys();loadProviders();
  }catch(e){toast(e.message,true)}
}
async function updKey(key,patch){
  try{
    const list=await api('/admin/api/providers/'+CUR_PROV+'/keys');
    const cur=list.find(x=>x.key===key)||{};
    const body=Object.assign({},cur,patch);
    await api('/admin/api/providers/'+CUR_PROV+'/keys/'+encodeURIComponent(key),{method:'PUT',body:JSON.stringify(body)});
    await loadProviders(); // 同步缓存，否则编辑供应商时明细拿到旧数据，保存会把刚改的参数覆盖回去
  }catch(e){toast(e.message,true)}
}
// 从密钥池跳到「日志」页并按该密钥 + 供应商筛选
function logFilterByKey(mask,provId){
  closeModal('mKeys');
  LOGFILTER={model:'',provider_id:provId||'',status:'',from:'',to:'',q:'',up_key:mask};
  LOGPAGE.page=1;
  logSyncFilterUI();
  go('logs');
  loadLogs();
}
function delProviderKey(key){
  confirmBox('删除密钥','确认删除该密钥？使用它的请求会自动轮换到其余密钥。',async()=>{
    try{await api('/admin/api/providers/'+CUR_PROV+'/keys/'+encodeURIComponent(key),{method:'DELETE'});toast('已删除');await renderKeys();loadProviders()}catch(e){toast(e.message,true)}
  });
}

/* ── 平台模型 ── */
// 成员命中统计缓存：'供应商名|上游模型名' → [命中次数, 失败次数]
let MEMBER_HITS=null, MEMBER_HITS_WIN=60;
// 拉取供应商健康数据里的 member_hits，扁平化成「供应商|模型」索引。
async function ensureMemberHits(){
  try{
    const d=await api('/admin/api/providers/health');
    MEMBER_HITS_WIN=d.window_minutes||60;
    const m=new Map();
    (d.providers||[]).forEach(p=>{
      const hits=p.member_hits||{};
      Object.keys(hits).forEach(model=>{
        const v=hits[model]||[0,0];
        m.set(p.name+'|'+model,[Number(v[0])||0,Number(v[1])||0]);
      });
    });
    MEMBER_HITS=m;
  }catch(e){MEMBER_HITS=new Map()}
  return MEMBER_HITS;
}
// 成员徽章的 hover 提示：并入近 N 分钟命中/失败率
function memberTitle(m,win){
  const base='权重 '+m.weight+' · 优先级 '+m.priority;
  if(!MEMBER_HITS)return base;
  const hit=MEMBER_HITS.get((m.provider_name||'')+'|'+(m.model||''));
  if(!hit||!hit[0])return base+' · 近'+(win||MEMBER_HITS_WIN)+'分钟无调用';
  const calls=hit[0], errs=hit[1];
  const rate=((calls-errs)*100/calls).toFixed(1);
  return base+' · 近'+(win||MEMBER_HITS_WIN)+'分钟 '+calls+' 次，失败 '+errs+'（成功率 '+rate+'%）';
}
async function loadPlatforms(){
  PLATS=await api('/admin/api/platform-models');
  await ensureMemberHits();
  document.querySelector('#platTable tbody').innerHTML=PLATS.map(p=>`<tr>
    <td><b>${esc(p.name)}</b></td>
    <td class="muted-xs">${esc((p.aliases||[]).join('，'))}</td>
    <td><span class="badge badge-muted">${esc(p.strategy||'sticky')}</span></td>
    <td style="max-width:340px;white-space:normal">${(p.members_view||[]).map(m=>`<span class="badge ${m.enabled?'badge-ok':'badge-muted'}" title="${esc(memberTitle(m))}">${esc(m.provider_name)} / ${esc(m.model)} ×${m.weight}</span>`).join(' ')||'<span class="muted-xs">无成员</span>'}</td>
    <td><span class="badge ${p.enabled?'badge-ok':'badge-muted'}" style="cursor:pointer" title="${p.enabled?'点击停用':'点击启用'}" onclick="togglePlatform('${p.id}')">${p.enabled?'启用':'停用'}</span></td>
    <td>
      <button class="btn btn-outline btn-sm btn-icon" title="测试模型" onclick="openModelTest('${p.id}')"><span class="ic">${ICONS.zap}</span></button>
      <button class="btn btn-outline btn-sm btn-icon" title="编辑" onclick="openPlatformModal('${p.id}')"><span class="ic">${ICONS.pencil}</span></button>
      <button class="btn btn-danger btn-sm btn-icon" title="删除" onclick="delPlatform('${p.id}','${esc(p.name)}')"><span class="ic">${ICONS.trash}</span></button>
    </td></tr>`).join('')
    ||'<tr><td colspan="6"><div class="empty">还没有平台模型</div></td></tr>';
}
async function openPlatformModal(id){
  PROVS=await api('/admin/api/providers');
  PLATS=await api('/admin/api/platform-models');
  const p=PLATS.find(x=>x.id===id)||{};
  document.getElementById('mPlatformTitle').textContent=id?'编辑平台模型':'新增平台模型';
  document.getElementById('fPlatName').value=p.name||'';
  document.getElementById('fPlatAlias').value=(p.aliases||[]).join(', ');
  document.getElementById('fPlatStrategy').value=p.strategy||'sticky';
  document.getElementById('fPlatSticky').value=p.sticky_limit||0;
  document.getElementById('fPlatRetry').value=p.max_retry_members||3;
  document.getElementById('fPlatFirstByte').value=p.first_byte_timeout_sec||0;
  document.getElementById('fPlatStall').value=p.stall_timeout_sec||0;
  document.getElementById('mPlatform').dataset.id=id||'';
  // 先把所有供应商的模型拉齐，再渲染行（行内需要按 provider_model_id 反查供应商/模型名）
  PMODS={};
  await Promise.all(PROVS.map(async pv=>{PMODS[pv.id]=await api('/admin/api/providers/'+pv.id+'/models')}));
  const tb=document.querySelector('#memTable tbody');
  tb.innerHTML='';
  let members=(p.members_view||[]).map(m=>({provider_model_id:m.provider_model_id,weight:m.weight,priority:m.priority,enabled:m.enabled}));
  if(!members.length)members=[{provider_model_id:'',weight:1,priority:0,enabled:true}];
  members.forEach(m=>addMemRow(m));
  openModal('mPlatform');
}
function pmById(pid){
  for(const pv of PROVS){
    const hit=(PMODS[pv.id]||[]).find(x=>x.id===pid);
    if(hit)return{provId:pv.id,provName:pv.name,model:hit.model};
  }
  return null;
}
function addMemRow(m){
  m=m||{provider_model_id:'',weight:1,priority:0,enabled:true};
  const tb=document.querySelector('#memTable tbody');
  const tr=document.createElement('tr');
  const info=m.provider_model_id?pmById(m.provider_model_id):null;
  const provName=info?info.provName:'';
  const modelName=info?info.model:'';
  tr.innerHTML=`<td style="white-space:nowrap">
      <input class="input input-sm mem-prov" placeholder="选择供应商" value="${esc(provName)}" autocomplete="off" style="width:150px">
      <span class="muted-xs">›</span>
      <input class="input input-sm mem-pm" placeholder="先选供应商" value="${esc(modelName)}" autocomplete="off" style="width:170px" ${provName?'':'disabled'}>
    </td>
    <td><input class="input input-sm mem-w" type="number" value="${m.weight||1}" min="1" style="width:64px"></td>
    <td><input class="input input-sm mem-pr" type="number" value="${m.priority||0}" style="width:64px"></td>
    <td><input class="mem-en" type="checkbox" ${m.enabled?'checked':''} style="width:15px;height:15px;accent-color:var(--primary)"></td>
    <td><button class="btn btn-danger btn-sm btn-icon" title="移除" onclick="this.closest('tr').remove()"><span class="ic">${ICONS.trash}</span></button></td>`;
  tb.appendChild(tr);
  if(info)tr.dataset.prov=info.provId;
  const provInput=tr.querySelector('.mem-prov'),pmInput=tr.querySelector('.mem-pm');
  // 供应商：可搜索下拉；真正切换供应商时清空模型并记录到行上
  bindSearchSelect(provInput,()=>PROVS.map(x=>x.name),name=>{
    const pv=PROVS.find(x=>x.name===name);
    if(!pv)return;
    if(tr.dataset.prov!==pv.id){pmInput.value='';tr.dataset.prov=pv.id}
    pmInput.disabled=false;
  });
  // 模型：候选来自当前行已选供应商；未选供应商前禁用
  bindSearchSelect(pmInput,()=>(PMODS[tr.dataset.prov]||[]).map(x=>x.model),null);
}
async function savePlatform(){
  const id=document.getElementById('mPlatform').dataset.id;
  const name=document.getElementById('fPlatName').value.trim();
  if(!name){toast('对外名称必填',true);return}
  const aliases=document.getElementById('fPlatAlias').value.split(',').map(s=>s.trim()).filter(Boolean);
  const members=[];
  let bad=false;
  document.querySelectorAll('#memTable tbody tr').forEach(tr=>{
    const pname=tr.querySelector('.mem-prov').value.trim();
    const mname=tr.querySelector('.mem-pm').value.trim();
    if(!pname&&!mname)return; // 空行跳过
    const pv=PROVS.find(x=>x.name===pname);
    const pm=pv?(PMODS[pv.id]||[]).find(x=>x.model===mname):null;
    if(!pm){bad=true;tr.querySelector('.mem-pm').style.borderColor='var(--danger, #d33)';return}
    members.push({provider_model_id:pm.id,weight:+tr.querySelector('.mem-w').value||1,priority:+tr.querySelector('.mem-pr').value||0,enabled:tr.querySelector('.mem-en').checked});
  });
  if(bad){toast('有成员未匹配到「供应商 + 模型」，请补全后再保存',true);return}
  if(!members.length){toast('至少需要一个成员',true);return}
  const body={name,aliases,strategy:document.getElementById('fPlatStrategy').value,sticky_limit:+document.getElementById('fPlatSticky').value||0,max_retry_members:+document.getElementById('fPlatRetry').value||3,first_byte_timeout_sec:+document.getElementById('fPlatFirstByte').value||0,stall_timeout_sec:+document.getElementById('fPlatStall').value||0,enabled:true,members};
  try{
    if(id){await api('/admin/api/platform-models/'+id,{method:'PUT',body:JSON.stringify(body)})}
    else{await api('/admin/api/platform-models',{method:'POST',body:JSON.stringify(body)})}
    closeModal('mPlatform');toast('已保存');loadPlatforms();
  }catch(e){toast(e.message,true)}
}
function delPlatform(id,name){
  confirmBox('删除平台模型','确认删除「'+name+'」？调用方将无法再使用该模型名。',async()=>{
    try{await api('/admin/api/platform-models/'+id,{method:'DELETE'});toast('已删除');loadPlatforms()}catch(e){toast(e.message,true)}
  });
}

/* ── 密钥 ── */
let KEY_MODEL_CACHE=null;   // 全部平台模型名（弹窗复选列表用）
let EDITING_KEY=null;       // 当前编辑中的密钥；null=新建

async function ensureKeyModels(){
  if(KEY_MODEL_CACHE)return KEY_MODEL_CACHE;
  const pms=await api('/admin/api/platform-models');
  KEY_MODEL_CACHE=pms.filter(p=>p.enabled).map(p=>p.name);
  return KEY_MODEL_CACHE;
}

async function loadKeys(){
  const keys=await api('/admin/api/keys');
  document.querySelector('#keyTable tbody').innerHTML=keys.map(k=>{
    const models=(k.models&&k.models.length)?k.models.map(m=>`<span class="badge badge-muted">${esc(m)}</span>`).join(' '):'<span class="muted-xs">不限（全部）</span>';
    const uT=k.usage_today||{}, uM=k.usage_month||{};
    const pTok=PURE.quotaProgress(uT.tokens||0,k.daily_token_limit);
    const pCost=PURE.quotaProgress(uT.cost_micros||0,k.daily_cost_micros);
    const pMTok=PURE.quotaProgress(uM.tokens||0,k.monthly_token_limit);
    const pMCost=PURE.quotaProgress(uM.cost_micros||0,k.monthly_cost_micros);
    const bar=(p,label,val)=>`<div class="quota-bar ${p.cls}" title="${esc(label)}：${esc(val)}（${p.text}）"><i style="width:${Math.min(100,p.pct)}%"></i></div>`;
    const badge=(p,label)=>p.cls==='quota-full'||p.cls==='quota-warn'?`<span class="badge ${p.cls==='quota-full'?'badge-err':'badge-warn'}">${label} ${p.text}</span>`:'';
    const quotas=[badge(pTok,'日token'),badge(pCost,'日费用'),badge(pMTok,'月token'),badge(pMCost,'月费用')].filter(Boolean).join(' ');
    const usage=`<div class="muted-xs">今日 ${uT.requests||0} 次 · ${fmtNum(uT.tokens||0)} tok · ${PURE.fmtUSD(uT.cost_micros||0)}</div>
      <div class="muted-xs">本月 ${uM.requests||0} 次 · ${fmtNum(uM.tokens||0)} tok · ${PURE.fmtUSD(uM.cost_micros||0)}</div>
      ${bar(pTok,'今日 token 配额',fmtNum(uT.tokens||0))}
      ${bar(pCost,'今日费用配额',PURE.fmtUSD(uT.cost_micros||0))}
      ${bar(pMTok,'本月 token 配额',fmtNum(uM.tokens||0))}
      ${bar(pMCost,'本月费用配额',PURE.fmtUSD(uM.cost_micros||0))}
      ${quotas?`<div style="margin-top:4px">${quotas}</div>`:''}
      ${k.expires_at?`<div class="muted-xs">到期 ${fmtTime(k.expires_at)}</div>`:''}
      ${k.rate_limit?`<div class="muted-xs">限速 ${k.rate_limit} 次 / ${k.rate_window_sec||60}s</div>`:''}`;
    return `<tr>
    <td><span class="key-chip mono" style="white-space:normal;word-break:break-all;max-width:420px;display:inline-block">${esc(k.key)}</span></td>
    <td><input class="input input-sm" value="${esc(k.note||'')}" placeholder="未命名" onchange="updApiKeyNote('${esc(k.key)}',this.value)"></td>
    <td>${models}</td>
    <td style="min-width:210px">${usage}</td>
    <td class="muted-xs">${fmtTime(k.created_at)}</td>
    <td>
      <button class="btn btn-outline btn-sm btn-icon" title="编辑配额与可用模型" onclick="openKeyModal('${esc(k.key)}')"><span class="ic">${ICONS.pencil}</span></button>
      <button class="btn btn-outline btn-sm btn-icon" title="复制完整密钥" onclick="copyText('${esc(k.key)}')"><span class="ic">${ICONS.copy}</span></button>
      <button class="btn btn-danger btn-sm btn-icon" title="删除" onclick="delKey('${esc(k.key)}')"><span class="ic">${ICONS.trash}</span></button>
    </td></tr>`;
  }).join('')
    ||'<tr><td colspan="6"><div class="empty">暂无密钥</div></td></tr>';
}

// 行内改备注：失焦/回车即保存
async function updApiKeyNote(key,note){
  try{
    await api('/admin/api/keys/'+encodeURIComponent(key),{method:'PUT',body:JSON.stringify({note:note.trim()})});
    toast('备注已更新');
  }catch(e){toast(e.message,true);loadKeys()}
}

// 打开新建/编辑弹窗
function keyExpiryToInput(ts){
  if(!ts)return '';
  const d=new Date(ts*1000);
  return d.getFullYear()+'-'+String(d.getMonth()+1).padStart(2,'0')+'-'+String(d.getDate()).padStart(2,'0')+'T'+String(d.getHours()).padStart(2,'0')+':'+String(d.getMinutes()).padStart(2,'0');
}
async function openKeyModal(key){
  EDITING_KEY=key||null;
  const names=await ensureKeyModels();
  let current=[], k=null;
  if(key){
    const keys=await api('/admin/api/keys');
    k=keys.find(x=>x.key===key);
    current=(k&&k.models)||[];
    document.getElementById('mApiKeyTitle').textContent='编辑密钥';
    document.getElementById('fApiKeySave').textContent='保存';
  }else{
    document.getElementById('mApiKeyTitle').textContent='新建密钥';
    document.getElementById('fApiKeySave').textContent='创建';
  }
  document.getElementById('fApiKeyNote').value=(k&&k.note)||'';
  document.getElementById('fApiKeyExpires').value=keyExpiryToInput(k&&k.expires_at);
  document.getElementById('fApiKeyDayTok').value=(k&&k.daily_token_limit)||0;
  document.getElementById('fApiKeyMonthTok').value=(k&&k.monthly_token_limit)||0;
  document.getElementById('fApiKeyDayCost').value=PURE.microsToPrice(k&&k.daily_cost_micros);
  document.getElementById('fApiKeyMonthCost').value=PURE.microsToPrice(k&&k.monthly_cost_micros);
  document.getElementById('fApiKeyRate').value=(k&&k.rate_limit)||0;
  document.getElementById('fApiKeyRateWin').value=(k&&k.rate_window_sec)||60;
  document.getElementById('fApiKeyModels').innerHTML=names.map(n=>`
    <label class="mitem"><input type="checkbox" value="${esc(n)}" ${current.includes(n)?'checked':''} onchange="keyModelsCount()"><span class="nm">${esc(n)}</span></label>
  `).join('')||'<div class="empty">暂无启用的平台模型</div>';
  keyModelsCount();
  openModal('mApiKey');
}

function keyModelsAll(on){
  document.querySelectorAll('#fApiKeyModels input[type=checkbox]').forEach(c=>c.checked=on);
  keyModelsCount();
}
function keyModelsCount(){
  const all=document.querySelectorAll('#fApiKeyModels input[type=checkbox]').length;
  const sel=document.querySelectorAll('#fApiKeyModels input[type=checkbox]:checked').length;
  const el=document.getElementById('fApiKeyCount');
  if(el)el.textContent = sel===0 ? ('已选 0 / '+all+' —— 不限制，全部可用') : ('已选 '+sel+' / '+all);
}
function keyModelsSelected(){
  return [...document.querySelectorAll('#fApiKeyModels input[type=checkbox]:checked')].map(c=>c.value);
}

async function saveApiKey(){
  const note=document.getElementById('fApiKeyNote').value.trim();
  const models=keyModelsSelected();
  const num=(id)=>Math.max(0,Number(document.getElementById(id).value)||0);
  const ex=document.getElementById('fApiKeyExpires').value;
  const body={
    note, models,
    daily_token_limit:num('fApiKeyDayTok'),
    monthly_token_limit:num('fApiKeyMonthTok'),
    daily_cost_micros:PURE.priceToMicros(document.getElementById('fApiKeyDayCost').value),
    monthly_cost_micros:PURE.priceToMicros(document.getElementById('fApiKeyMonthCost').value),
    rate_limit:num('fApiKeyRate'),
    rate_window_sec:num('fApiKeyRateWin'),
    expires_at:ex?Math.floor(new Date(ex).getTime()/1000):0,
  };
  try{
    if(EDITING_KEY){
      await api('/admin/api/keys/'+encodeURIComponent(EDITING_KEY),{method:'PUT',body:JSON.stringify(body)});
      toast('已保存');
    }else{
      const k=await api('/admin/api/keys',{method:'POST',body:JSON.stringify(body)});
      toast('已创建：'+k.key);
    }
    closeModal('mApiKey');
    loadKeys();
  }catch(e){toast(e.message,true)}
}

async function createKey(){
  // 兼容旧调用入口：直接打开弹窗
  openKeyModal();
}
function copyText(t){
  const done=()=>toast('已复制到剪贴板');
  const fallback=()=>{
    const ta=document.createElement('textarea');
    ta.value=t;ta.style.position='fixed';ta.style.opacity='0';
    document.body.appendChild(ta);ta.select();
    try{document.execCommand('copy');done()}catch(e){toast('复制失败，请手动选择',true)}
    ta.remove();
  };
  if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(t).then(done).catch(fallback)}
  else fallback();
}
function delKey(key){
  confirmBox('删除密钥','确认删除 '+key.slice(0,10)+'… ？使用该密钥的调用将立即失效。',async()=>{
    try{await api('/admin/api/keys/'+key,{method:'DELETE'});toast('已删除');loadKeys()}catch(e){toast(e.message,true)}
  });
}

/* ── 设置 ── */
async function loadSettings(){
  const s=await api('/admin/api/settings');
  document.getElementById('setChat').value=s.chat_timeout_seconds;
  document.getElementById('setModels').value=s.models_timeout_seconds;
  document.getElementById('setCdBase').value=s.cooldown_base_seconds;
  document.getElementById('setCdMax').value=s.cooldown_max_seconds;
  document.getElementById('setDebug').value=s.debug_payloads?'1':'0';
  document.getElementById('setLogDays').value=s.log_retention_days||30;
  document.getElementById('setStickyMax').value=s.sticky_max_entries||8192;
  document.getElementById('setHealthWindow').value=s.health_window_minutes||60;
  const ex=document.getElementById('setExhausted');
  if(ex)ex.value=s.exhausted_cooldown_seconds||1800;
  const fb=document.getElementById('setFirstByte');
  if(fb)fb.value=(s.first_byte_timeout_sec==null?120:s.first_byte_timeout_sec);
  const stl=document.getElementById('setStall');
  if(stl)stl.value=(s.stall_timeout_sec==null?300:s.stall_timeout_sec);
  const rt=document.getElementById('setRetries');
  if(rt)rt.value=(s.timeout_retries==null?1:s.timeout_retries);
  const hb=document.getElementById('setHeartbeat');
  if(hb)hb.value=(s.pre_commit_heartbeat_sec==null?5:s.pre_commit_heartbeat_sec);
  checkChatTimeout();
}
// 对话超时异常警示（>600s 提示，>1800s 会被服务端钳制）
function checkChatTimeout(){
  const el=document.getElementById('setChat'), hint=document.getElementById('setChatHint');
  if(!el||!hint)return;
  const v=+el.value||0;
  if(v>1800){
    hint.innerHTML='<b style="color:var(--danger,#d33)">超出上限，保存后会被钳制为 1800 秒。</b> 单次对话请求的最长耗时（含流式传输）。';
  }else if(v>600){
    hint.innerHTML='<b style="color:#c07a00">偏大：挂起的上游请求会长期占住密钥并发槽，建议 60~600 秒。</b> 默认 600，范围 10~1800。';
  }else{
    hint.textContent='单次对话请求的最长耗时（含流式传输），默认 600，范围 10~1800。';
  }
}
// 秒数转易读时长
const fmtDur=PURE.fmtDur;
async function recoverProvider(id){
  try{await api('/admin/api/providers/'+id+'/recover',{method:'POST'});toast('已恢复');loadProviders()}catch(e){toast(e.message,true)}
}
function exportConfig(){
  const a=document.createElement('a');
  a.href='/admin/api/config/export';
  a.download='';
  document.body.appendChild(a);a.click();a.remove();
}
function importConfig(input){
  const f=input.files&&input.files[0];
  if(!f)return;
  const rd=new FileReader();
  rd.onload=()=>{
    let txt=String(rd.result||'');
    confirmBox('导入配置','将整体替换现有供应商 / 平台模型 / 客户端密钥 / 设置（含管理密码），确认导入？',async()=>{
      try{
        const r=await api('/admin/api/config/import',{method:'POST',body:txt});
        toast('已导入：供应商 '+r.providers+' 个、平台模型 '+r.platform_models+' 个');
        loadProviders();loadPlatforms&&loadPlatforms();loadKeys&&loadKeys();loadSettings();
      }catch(e){toast(e.message,true)}
    });
  };
  rd.readAsText(f);
  input.value='';
}
async function saveSettings(){
  const body={chat_timeout_seconds:+document.getElementById('setChat').value,models_timeout_seconds:+document.getElementById('setModels').value,cooldown_base_seconds:+document.getElementById('setCdBase').value,cooldown_max_seconds:+document.getElementById('setCdMax').value,exhausted_cooldown_seconds:+document.getElementById('setExhausted').value||1800,first_byte_timeout_sec:+document.getElementById('setFirstByte').value,stall_timeout_sec:+document.getElementById('setStall').value,timeout_retries:+document.getElementById('setRetries').value,pre_commit_heartbeat_sec:+document.getElementById('setHeartbeat').value,debug_payloads:document.getElementById('setDebug').value==='1',log_retention_days:+document.getElementById('setLogDays').value||30,sticky_max_entries:+document.getElementById('setStickyMax').value||8192,health_window_minutes:+document.getElementById('setHealthWindow').value||60};
  try{await api('/admin/api/settings',{method:'PUT',body:JSON.stringify(body)});toast('已保存')}catch(e){toast(e.message,true)}
}
async function changePwd(){
  const body={current_password:document.getElementById('pwOld').value,new_password:document.getElementById('pwNew').value};
  try{await api('/admin/api/password',{method:'POST',body:JSON.stringify(body)});toast('密码已修改');document.getElementById('pwOld').value='';document.getElementById('pwNew').value=''}catch(e){toast(e.message,true)}
}

/* ── 自定义可搜索下拉（与面板同风格，替代原生 datalist） ── */
const SSSTATE={input:null,getItems:null,onPick:null};
function ssOpen(input,items,onPick){
  SSSTATE.input=input;SSSTATE.onPick=onPick||null;
  ssRender(items);
}
function ssRender(items){
  const input=SSSTATE.input;
  const list=document.getElementById('ssList');
  const q=input.value.trim().toLowerCase();
  const hits=items.filter(x=>!q||x.toLowerCase().includes(q));
  const r=input.getBoundingClientRect();
  list.style.left=Math.max(8,Math.round(r.left))+'px';
  list.style.top=Math.round(r.bottom+4)+'px';
  list.style.width=Math.max(Math.round(r.width),170)+'px';
  list.innerHTML=hits.length?hits.map(x=>`<div class="ss-item">${esc(x)}</div>`).join(''):'<div class="ss-item ss-none">无匹配项</div>';
  list.style.display='block';
  list.querySelectorAll('.ss-item:not(.ss-none)').forEach(el=>{
    el.addEventListener('mousedown',ev=>{ev.preventDefault();
      const pick=SSSTATE.onPick; // 先取回调：ssClose 会清空 SSSTATE
      input.value=el.textContent;
      ssClose();
      if(pick)pick(el.textContent);
    });
  });
}
function ssClose(){
  const l=document.getElementById('ssList');
  if(l)l.style.display='none';
  SSSTATE.input=null;SSSTATE.getItems=null;SSSTATE.onPick=null;
}
document.addEventListener('mousedown',e=>{
  const l=document.getElementById('ssList');
  if(l&&l.style.display==='block'&&SSSTATE.input&&!l.contains(e.target)&&e.target!==SSSTATE.input)ssClose();
});
// 页面滚动时把下拉重新贴到输入框下方（而非直接关闭）；下拉列表自身滚动除外
document.addEventListener('scroll',e=>{
  const l=document.getElementById('ssList');
  if(!SSSTATE.input||!l||l.style.display!=='block')return;
  if(l.contains(e.target))return;
  if(SSSTATE.getItems)ssRender(SSSTATE.getItems());
},true);
document.addEventListener('keydown',e=>{if(e.key==='Escape')ssClose()});
// bindSearchSelect：把任意输入框变成可搜索下拉。
// getItems() 每次打开时取候选；onPick(text) 选中后回调。
function bindSearchSelect(input,getItems,onPick){
  const open=()=>{SSSTATE.getItems=getItems;ssOpen(input,getItems(),onPick)};
  input.addEventListener('focus',open);
  input.addEventListener('input',()=>{
    open();
    // 输入内容与某候选完全一致（忽略大小写）时自动选中，不必点击下拉项
    const v=input.value.trim().toLowerCase();
    if(onPick&&v){
      const hit=(getItems()||[]).find(x=>x.toLowerCase()===v);
      if(hit){input.value=hit;ssClose();onPick(hit)}
    }
  });
  input.addEventListener('blur',()=>setTimeout(()=>{if(SSSTATE.input===input)ssClose()},150));
}

/* ── 请求日志 ── */
let LOGROWS=[],LOGPAGE={page:1,size:50,total:0};
let LOGFILTER={model:'',provider_id:'',status:'',from:'',to:'',q:'',client_key:''};
function logFilterQuery(){
  const q=new URLSearchParams();
  for(const k of ['model','provider_id','status','from','to','q','client_key']){
    if(LOGFILTER[k])q.set(k,LOGFILTER[k]);
  }
  return q.toString();
}
function logSyncFilterUI(){
  document.getElementById('logfModel').value=LOGFILTER.model||'';
  document.getElementById('logfProvider').value=LOGFILTER.provider_id||'';
  document.getElementById('logfStatus').value=LOGFILTER.status||'';
  document.getElementById('logfFrom').value=LOGFILTER.from||'';
  document.getElementById('logfTo').value=LOGFILTER.to||'';
  document.getElementById('logfQ').value=LOGFILTER.q||'';
  document.getElementById('logfClientKey').value=LOGFILTER.client_key||'';
  const active=['model','provider_id','status','from','to','q','client_key','up_key'].filter(k=>LOGFILTER[k]).length;
  let hint=active?('已应用 '+active+' 项筛选'):'';
  if(LOGFILTER.up_key)hint+='（上游密钥 '+maskKeyLikeGo(LOGFILTER.up_key)+'）';
  if(LOGFILTER.client_key)hint+='（客户端密钥 '+maskKeyLikeGo(LOGFILTER.client_key)+'）';
  document.getElementById('logFilterHint').textContent=hint;
  const kc=document.getElementById('logfKeyClear');
  if(kc)kc.style.display=LOGFILTER.up_key?'':'none';
}
function logApplyFilter(){
  LOGFILTER.model=document.getElementById('logfModel').value;
  LOGFILTER.provider_id=document.getElementById('logfProvider').value;
  LOGFILTER.status=document.getElementById('logfStatus').value;
  LOGFILTER.from=document.getElementById('logfFrom').value;
  LOGFILTER.to=document.getElementById('logfTo').value;
  LOGFILTER.q=document.getElementById('logfQ').value.trim();
  LOGFILTER.client_key=document.getElementById('logfClientKey').value.trim();
  LOGPAGE.page=1; // 改条件后回到第 1 页
  logSyncFilterUI();
  loadLogs();
}
function logClearFilter(){
  LOGFILTER={model:'',provider_id:'',status:'',from:'',to:'',q:'',client_key:''};
  LOGPAGE.page=1;
  logSyncFilterUI();
  loadLogs();
}
// 用当前模型/供应商列表填充筛选下拉（保留已选值）
function logFillFilterOptions(){
  const m=document.getElementById('logfModel'), p=document.getElementById('logfProvider');
  const curM=m.value, curP=p.value;
  m.innerHTML='<option value="">全部模型</option>'+(PLATS||[]).map(x=>`<option value="${esc(x.name)}">${esc(x.name)}</option>`).join('');
  p.innerHTML='<option value="">全部供应商</option>'+(PROVS||[]).map(x=>`<option value="${esc(x.id)}">${esc(x.name)}</option>`).join('');
  m.value=curM; p.value=curP;
}
function logGoPage(p){
  const pages=Math.max(1,Math.ceil(LOGPAGE.total/LOGPAGE.size));
  LOGPAGE.page=Math.min(Math.max(1,p),pages);
  loadLogs();
}
// 导出当前筛选结果为 CSV（用 cookie 鉴权，blob 下载）
function exportLogsCsv(){
  const fq=logFilterQuery();
  const url='/admin/api/logs/export'+(fq?'?'+fq:'');
  fetch(url).then(r=>{
    if(!r.ok)throw new Error('HTTP '+r.status);
    return r.blob();
  }).then(b=>{
    const a=document.createElement('a');
    const u=URL.createObjectURL(b);
    a.href=u;a.download='gateway-logs-'+new Date().toISOString().slice(0,10)+'.csv';
    document.body.appendChild(a);a.click();a.remove();
    setTimeout(()=>URL.revokeObjectURL(u),1000);
    toast('已导出 CSV');
  }).catch(e=>toast('导出失败: '+e.message,true));
}
async function loadLogs(){
  try{
    await ensureKeyNotes();
    logFillFilterOptions();
    const fq=logFilterQuery();
    const d=await api('/admin/api/logs?page='+LOGPAGE.page+'&page_size='+LOGPAGE.size+(fq?'&'+fq:''));
    LOGROWS=d.logs||[];
    LOGPAGE.total=d.total||0;
    const pages=Math.max(1,Math.ceil(LOGPAGE.total/LOGPAGE.size));
    if(LOGPAGE.page>pages){LOGPAGE.page=pages}
    document.getElementById('logPager').textContent='第 '+LOGPAGE.page+' / '+pages+' 页 · 共 '+LOGPAGE.total+' 条';
    document.getElementById('logPrev').disabled=LOGPAGE.page<=1;
    document.getElementById('logNext').disabled=LOGPAGE.page>=pages;
    document.querySelector('#logsTable tbody').innerHTML=LOGROWS.map((l,i)=>`<tr>
    <td>${fmtTime(l.time)}</td><td>${esc(l.key_note||'-')}</td><td>${esc(l.model)}</td>
    <td>${esc(l.provider||'-')}</td><td>${esc(l.upstream_model||'-')}</td><td class="muted-xs" title="${esc(l.upstream_key||'')}">${esc(upKeyLabel(l.provider,l.upstream_key))}</td><td>${l.latency_ms} ms</td>
    <td>${l.ttft_ms?l.ttft_ms+' ms':'-'}</td>
    <td>${decodeSpeed(l.completion_tokens,l.latency_ms,l.ttft_ms)}</td>
    <td>${l.prompt_tokens||0} / ${l.completion_tokens||0}</td>
    <td>${statusBadge(l,'LOGROWS')}</td></tr>`).join('')
    ||'<tr><td colspan="11"><div class="empty">暂无请求日志</div></td></tr>';
  }catch(e){toast(e.message,true)}
}
// 组装当前详情的诊断 JSON（无 debug 报文时也用 error/http_status 兜底）
function buildLogDiagnostic(l){
  let d=null;
  try{d=JSON.parse(l.debug)}catch(e){}
  if(d&&typeof d==='object'){
    // 补上日志行自身的状态，便于排障时对照
    if(d.http_status==null&&l.error){const m=(l.error||'').match(/^(\d{3})\s/);if(m)d.http_status=Number(m[1])}
    if(d.error==null&&l.error)d.error=l.error;
    d.log={time:l.time,model:l.model,provider:l.provider,upstream_model:l.upstream_model,
      status:l.status,latency_ms:l.latency_ms,ttft_ms:l.ttft_ms,req_id:l.req_id||''};
    return d;
  }
  const m=(l.error||'').match(/^(\d{3})\s/);
  return {
    http_status:m?Number(m[1]):null,
    error:l.error||'',
    log:{time:l.time,model:l.model,provider:l.provider,upstream_model:l.upstream_model,
      status:l.status,latency_ms:l.latency_ms,ttft_ms:l.ttft_ms,req_id:l.req_id||''},
    note:'该记录未保存报文（可在设置页开启调试模式以记录完整请求/响应）'
  };
}
function copyLogDiagnostic(){
  const l=LOGDETAIL_CUR;
  if(!l){toast('无可复制的数据',true);return}
  const txt=JSON.stringify(buildLogDiagnostic(l),null,2);
  const done=()=>toast('已复制诊断 JSON');
  if(navigator.clipboard&&navigator.clipboard.writeText){
    navigator.clipboard.writeText(txt).then(done).catch(()=>fallbackCopy(txt,done));
  }else{
    fallbackCopy(txt,done);
  }
}
function fallbackCopy(txt,onDone){
  const ta=document.createElement('textarea');
  ta.value=txt;ta.style.position='fixed';ta.style.opacity='0';
  document.body.appendChild(ta);ta.select();
  try{document.execCommand('copy');onDone()}catch(e){toast('复制失败，请手动选择文本',true)}
  ta.remove();
}

// 结果徽章：失败/中断可点击弹窗看详情
function statusBadge(l,rowsName){
  const rows=(rowsName==='STATLOGS')?(window.STATLOGS||[]):LOGROWS;
  const idx=rows.indexOf(l);
  const open='onclick="showLogDetail(\''+rowsName+'\','+idx+')" style="cursor:pointer;text-decoration:underline dotted"';
  // 状态码优先：有 http_status 就显示数字（200/400/429…），否则退回三态文案
  const code=Number(l.http_status)||0;
  const tip=l.status===2?'客户端中断':(l.error?'上游失败':(l.status===0?'成功':''));
  if(code>0){
    const cls=code<300?'badge-ok':(code<500?'badge-err':'badge-warn');
    return `<span class="badge ${cls}" ${open} title="${esc(tip)}${l.error?'：'+esc(l.error):''}">${code}</span>`;
  }
  if(l.status===2)return '<span class="badge badge-warn" '+open+' title="点击查看中断原因">中断</span>';
  if(l.error)return '<span class="badge badge-err" '+open+' title="点击查看失败原因">失败</span>';
  return '<span class="badge badge-ok" '+open+' title="点击查看请求详情">成功</span>';
}

// 失败详情弹窗：展示错误摘要、HTTP 状态码、上游返回 JSON、请求报文。
// rowsName 指定数据来自哪个数组（日志页 LOGROWS / 统计页 STATLOGS）。
let LOGDETAIL_CUR=null; // 当前详情弹窗的数据行（复制诊断用）
function showLogDetail(rowsName,i){
  const rows=(rowsName==='STATLOGS')?(window.STATLOGS||[]):LOGROWS;
  const l=rows[i];
  if(!l)return;
  LOGDETAIL_CUR=l;
  document.getElementById('mLogTitle').textContent='· '+(l.model||'')+' · '+fmtTime(l.time)+(l.req_id?' · #'+l.req_id:'');
  let d=null;
  try{d=JSON.parse(l.debug)}catch(e){}
  const sec=(title,txt)=>'<div style="margin-bottom:14px"><div class="label" style="margin-bottom:4px">'+title+'</div><pre class="guide-pre" style="max-height:260px;white-space:pre-wrap">'+esc(txt||'(空)')+'</pre></div>';

  // ── 顶部摘要：错误原因 + 关键指标 ──
  const kind=l.status===2?'客户端中断':(l.error?'上游失败':'成功');
  const badge=l.status===2?'badge-warn':(l.error?'badge-err':'badge-ok');
  let httpStatus=null;
  if(d&&d.http_status!=null)httpStatus=d.http_status;
  else if(d&&d.upstream_response&&d.upstream_response.status!=null)httpStatus=d.upstream_response.status;
  else{const m=(l.error||'').match(/^(\d{3})\s/);if(m)httpStatus=Number(m[1]);} // 历史记录从错误文案提取
  let sum='<div style="padding:10px 12px;margin-bottom:16px;border:1px solid var(--border);border-radius:8px;background:var(--card)">';
  sum+='<div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap"><span class="badge '+badge+'">'+kind+'</span>';
  if(httpStatus!=null)sum+='<span class="badge '+(httpStatus>=400?'badge-err':'badge-ok')+'">HTTP '+httpStatus+'</span>';
  sum+='<span class="muted-xs">'+esc(l.provider||'-')+' · '+esc(l.upstream_model||l.model||'')+'</span></div>';
  if(l.error)sum+='<div style="margin-top:8px;font-weight:500">'+esc(l.error)+'</div>';
  sum+='<div class="muted-xs" style="margin-top:6px">耗时 '+l.latency_ms+' ms · 首字 '+(l.ttft_ms?l.ttft_ms+' ms':'-')+' · tokens '+(l.prompt_tokens||0)+' / '+(l.completion_tokens||0)+' · 费用 '+PURE.fmtUSD(l.cost_micros||0)+'</div>';
  sum+='</div>';
  document.getElementById('logDetailSummary').innerHTML=sum;

  let html='';
  if(d){
    if(d.client_request)html+=sec('客户端请求',typeof d.client_request==='string'?d.client_request:JSON.stringify(d.client_request,null,2));
    const ur=d.upstream_request||{};
    html+=sec('上游请求（'+(ur.url||'')+' · 密钥 '+(ur.key||'')+'）','model: '+(ur.model||'')+'\n'+(ur.body||''));
    const rp=d.upstream_response||{};
    html+=sec('上游响应（HTTP '+(rp.status!=null?rp.status:'-')+'）',rp.body||'');
  }else{
    html=sec('调试数据',l.debug||'(未记录报文；可在设置页开启调试模式)');
  }
  const upNote=KEYNOTE_MAP&&KEYNOTE_MAP.get((l.provider||'')+'|'+(l.upstream_key||''));
  if(upNote){
    html='<div style="margin-bottom:14px"><div class="label" style="margin-bottom:4px">上游密钥</div><div><b>'+esc(upNote)+'</b> <span class="muted-xs">'+esc(l.upstream_key||'')+'</span></div></div>'+html;
  }
  document.getElementById('logDetailBody').innerHTML=html;
  openModal('mLogDetail');
}

/* ── 平台模型：启用/停用切换 ── */
async function togglePlatform(id){
  const p=PLATS.find(x=>x.id===id);
  if(!p)return;
  const body={name:p.name,aliases:p.aliases||[],strategy:p.strategy||'sticky',sticky_limit:p.sticky_limit||0,max_retry_members:p.max_retry_members||3,enabled:!p.enabled,
    members:(p.members_view||[]).map(m=>({provider_model_id:m.provider_model_id,weight:m.weight,priority:m.priority,enabled:m.enabled}))};
  try{
    await api('/admin/api/platform-models/'+id,{method:'PUT',body:JSON.stringify(body)});
    toast((p.enabled?'已停用：':'已启用：')+p.name);
    loadPlatforms();
  }catch(e){toast(e.message,true)}
}

/* ── 模型连通性测试 ── */
let TEST_MODEL='';
function openModelTest(id){
  const p=PLATS.find(x=>x.id===id);
  if(!p)return;
  TEST_MODEL=p.name;
  document.getElementById('mTestModel').textContent='· '+p.name;
  document.getElementById('testResult').innerHTML='';
  openModal('mTest');
}
async function runModelTest(){
  const prompt=document.getElementById('fTestPrompt').value.trim()||'你好';
  const max=Math.max(0,Math.min(1024,+document.getElementById('fTestMax').value||0));
  const box=document.getElementById('testResult');
  const btn=document.getElementById('testRunBtn');
  btn.disabled=true;btn.textContent='测试中…';
  box.innerHTML='<div class="muted-xs">请求已按真实链路发出，等待上游响应…</div>';
  try{
    const r=await api('/admin/api/models/test',{method:'POST',body:JSON.stringify({model:TEST_MODEL,prompt,max_tokens:max})});
    if(r.ok){
      const u=r.usage||{};
      box.innerHTML='<div style="font-weight:600;color:var(--ok,#16a34a)">✓ 模型可用</div>'
        +'<div class="muted-xs" style="margin-top:2px">HTTP 200 · 时延 '+r.latency_ms+'ms · 输入 '+(u.prompt_tokens||0)+' / 输出 '+(u.completion_tokens||0)+' tokens'+(u.total_tokens?(' · 总 '+u.total_tokens):'')+'</div>'
        +'<pre class="guide-pre" style="max-height:200px;white-space:pre-wrap">'+esc(r.content||'(空回复)')+'</pre>';
      toast('模型可用，时延 '+r.latency_ms+'ms');
    }else{
      box.innerHTML='<div style="font-weight:600;color:var(--danger,#dc2626)">✗ 测试失败（HTTP '+r.http_status+'）</div>'
        +'<pre class="guide-pre" style="max-height:200px;white-space:pre-wrap">'+esc(r.error||'未知错误')+'</pre>';
      toast('模型测试失败',true);
    }
  }catch(e){
    box.innerHTML='<div style="font-weight:600;color:var(--danger,#dc2626)">✗ '+esc(e.message)+'</div>';
    toast('模型测试失败：'+e.message,true);
  }
  btn.disabled=false;btn.textContent='开始测试';
}

/* ── 使用指引 ── */
function renderGuide(){
  const origin=location.origin&&location.origin!=='null'?location.origin:('http://'+location.host);
  document.querySelectorAll('#v-guide .g-origin').forEach(el=>{el.textContent=origin});
  document.querySelectorAll('#guideToc a').forEach(a=>{
    a.onclick=()=>{const el=document.getElementById(a.dataset.t);if(el)el.scrollIntoView({behavior:'smooth',block:'start'})};
  });
}

/* ── 页签自动刷新：仅当前视图与浏览器页签均激活时；切回前台立即刷新一次 ── */
let STAT_TIMER=null;
function startStatAutoRefresh(){
  if(STAT_TIMER)clearInterval(STAT_TIMER);
  STAT_TIMER=setInterval(()=>{
    if(document.visibilityState!=='visible')return;
    if(CURVIEW==='stats')loadStats().catch(()=>{});
    if(CURVIEW==='providers')loadProviderHealth().catch(()=>{});
  },10000);
}
document.addEventListener('visibilitychange',()=>{
  if(document.visibilityState!=='visible')return;
  if(CURVIEW==='stats')loadStats().catch(()=>{});
  if(CURVIEW==='providers')loadProviderHealth().catch(()=>{});
});
window.addEventListener('focus',()=>{
  if(CURVIEW==='stats')loadStats().catch(()=>{});
  if(CURVIEW==='providers')loadProviderHealth().catch(()=>{});
});
/* 无论走「已登录直接进入」还是「表单登录」路径，定时器都要启动（幂等） */
startStatAutoRefresh();

/* ── 启动 ── */
(async function init(){
  try{await api('/admin/api/auth');showApp();go('stats');startStatAutoRefresh()}catch(e){showLogin()}
})();
