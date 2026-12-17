import {useEffect,useState,useRef} from 'react';
import {channelConnectionsAPI,environmentsAPI,type ChannelConnectionView} from '../../services/api';
import type {Environment} from '../../types';
import {Button} from '../ui/button';
import {Input} from '../ui/input';
import {Label} from '../ui/label';
import {Card,CardHeader,CardTitle,CardContent} from '../ui/card';
import {toast} from 'sonner';
import {msg91DraftFromConfig,msg91ConfigFromDraft} from '../../lib/msg91Connection';
import MSG91Fields from './MSG91Fields';
import ExotelFields,{emptyDomesticSMS} from './ExotelFields';
import {customerFacingMessage} from '../../lib/utils';

const retiredProvider=(provider:string)=>['twilio','whatsapp'].includes(provider.trim().toLowerCase());
type ConnectionProps={appId:string;channel:'sms'|'whatsapp';environmentId:string;onChanged:()=>Promise<void>;onLoaded?:(view:ChannelConnectionView)=>void};

export function Connection({appId,channel,environmentId,onChanged,onLoaded}:ConnectionProps){
 const [view,setView]=useState<ChannelConnectionView|null>(null);
 const [error,setError]=useState('');const [busy,setBusy]=useState(false);
 const [domestic,setDomestic]=useState(emptyDomesticSMS);
 const [msg91Draft,setMSG91Draft]=useState(()=>msg91DraftFromConfig());
 const saveInFlight=useRef(false);
 const defaultProvider=channel==='sms'?'msg91':'meta';
 const [form,setForm]=useState({provider:defaultProvider,credential_source:'byoc',account_id:'',sender_id:'',token:'',signing:''});
 useEffect(()=>{
  let live=true;setView(null);setError('');
  channelConnectionsAPI.get(appId,channel,environmentId).then(v=>{
   if(!live)return;
   const retired=retiredProvider(v.provider||'');
   setView(v);setDomestic(v.exotel||emptyDomesticSMS());setMSG91Draft(msg91DraftFromConfig(retired?undefined:v.msg91));onLoaded?.(v);
   setForm({provider:retired?defaultProvider:v.provider||defaultProvider,credential_source:retired?'byoc':v.credential_source||'byoc',account_id:retired?'':v.account_id||'',sender_id:retired?'':v.sender_id||'',token:'',signing:''});
  }).catch(()=>{if(live)setError('Could not load this connection. Check your access and retry.')});
  return()=>{live=false};
 },[appId,channel,environmentId,onLoaded,defaultProvider]);
 const save=async(disconnect=false)=>{
  if(!view||!view.writes_enabled||saveInFlight.current)return;
  saveInFlight.current=true;setBusy(true);setError('');
  try{
   if(form.provider==='twilio'||form.provider==='whatsapp'||disconnect&&view.retired)throw new Error('This connection is retired. Configure a new SMS connection to send messages.');
   const patch:Record<string,unknown>={revision:view.revision??0};
   if(disconnect)patch.disconnect=true;
   else {
    for(const field of ['provider','credential_source','account_id','sender_id'] as const){
     if(form.provider==='msg91'&&(field==='account_id'||field==='sender_id'&&form.credential_source==='system'))continue;
     if(view.inherited||form[field]!==view[field]||!view.revision)patch[field]=form[field];
    }
    if(form.provider==='msg91'&&form.credential_source==='byoc'){
     if(!form.token&&!(view.provider==='msg91'&&view.credential_source==='byoc'&&view.secret_configured?.authkey))throw new Error('Enter your SMS API key. Retired credentials cannot be reused.');
     if(!form.sender_id.trim())throw new Error('Enter your SMS sender header.');
     patch.msg91=msg91ConfigFromDraft(msg91Draft);
    }
    if(form.provider==='exotel')patch.exotel=domestic;
    if(form.credential_source==='byoc'){
     const tokenField=form.provider==='msg91'?'authkey':form.provider==='meta'?'access_token':form.provider==='exotel'?'api_token':'api_secret';
     patch.secrets={...(form.token?{[tokenField]:form.token}:{}),...(form.signing?{[form.provider==='exotel'?'api_key':'app_secret']:form.signing}:{})};
    }
   }
   const v=await channelConnectionsAPI.update(appId,channel,environmentId,patch);
   setView(v);setForm(f=>({...f,token:'',signing:''}));
   setMSG91Draft(msg91DraftFromConfig(v.msg91));
   await onChanged();toast.success(disconnect?'Connection disconnected':'Connection saved. Check configuration before sending.');
  }catch(e:any){setError(customerFacingMessage(e.response?.data?.error?.message||e.response?.data?.message||e.message||'Connection update failed. Reload before retrying.'))}
  finally{saveInFlight.current=false;setBusy(false)}
 };
 const validate=async()=>{
  if(!view||!view.writes_enabled||busy||retiredProvider(view.provider)||!view.revision)return;
  setBusy(true);setError('');
  try{setView(await channelConnectionsAPI.validate(appId,channel,environmentId,view.revision));toast.success('Configuration checked. No message was sent.')}
  catch{setError('Validation failed. Reload the connection and retry.')}
  finally{setBusy(false)}
 };
 const changeProvider=(provider:string)=>{
  const restore=provider===view?.provider&&!retiredProvider(provider);
  setForm({provider,credential_source:restore?view.credential_source:'byoc',account_id:restore?view.account_id:'',sender_id:restore?view.sender_id:'',token:'',signing:''});
  setMSG91Draft(msg91DraftFromConfig(restore?view.msg91:undefined));setDomestic(restore&&view.exotel?view.exotel:emptyDomesticSMS());setError('');
 };
 const changeSource=(credential_source:string)=>{
  const restore=form.provider===view?.provider&&credential_source===view.credential_source&&!retiredProvider(form.provider);
  setForm({...form,credential_source,account_id:restore?view.account_id:'',sender_id:restore?view.sender_id:'',token:'',signing:''});
  setMSG91Draft(msg91DraftFromConfig(restore?view.msg91:undefined));setError('');
 };
 const metaDisabled=form.provider==='meta'&&view?.meta_enabled===false;
 const disabled=busy||!view?.writes_enabled;
 const platformMSG91=form.provider==='msg91'&&form.credential_source==='system';
 const retired=!!view&&(!!view.retired||retiredProvider(view.provider||''));
 const prefix=`${channel}-connection`;
 let phones:{id:string;display_phone_number?:string}[]=[];try{const parsed=JSON.parse(view?.facts?.available_phone_numbers||'[]');if(Array.isArray(parsed))phones=parsed}catch{phones=[]}
 const tokenField=form.provider==='msg91'?'authkey':form.provider==='meta'?'access_token':form.provider==='exotel'?'api_token':'api_secret';
 return <Card data-testid={`connection-${channel}`} className="min-w-0" onKeyDown={event=>{if(event.key==='Enter'&&!event.nativeEvent.isComposing&&(event.target as HTMLElement).tagName==='INPUT'){event.preventDefault();void save()}}}>
  <CardHeader><CardTitle>{channel==='sms'?'SMS connection':'WhatsApp connection'}</CardTitle></CardHeader>
  <CardContent className="min-w-0 space-y-4">
   {error&&<p role="alert">{error}</p>}{!view&&!error&&<p role="status">Loading connection…</p>}
   {view&&<>
    <p>Configuration: <strong>{view.readiness||'not checked'}</strong>{view.inherited?' (inherited from application default)':''}</p>
    {retired&&<div className="space-y-1 rounded-md border p-3 text-sm"><strong>The previous connection has been retired.</strong><p>Historical records and credentials are preserved. Enter fresh SMS configuration below to send messages.</p>{view.account_id&&<p className="break-all">Historical account: {view.account_id}</p>}</div>}
    <div className="space-y-1"><Label htmlFor={`${prefix}-provider`}>Provider</Label><select id={`${prefix}-provider`} value={form.provider} disabled={disabled} onChange={event=>changeProvider(event.target.value)} className="block min-h-11 w-full min-w-0 rounded-md border bg-background px-3">
     {channel==='sms'?<><option value="msg91">SMS and OTP</option>{(view.exotel_enabled||view.provider==='exotel')&&<option value="exotel">Exotel (Indian domestic SMS)</option>}{view.provider==='vonage'&&<option value="vonage">Vonage (existing connection)</option>}</>:<option value="meta">Meta Cloud API</option>}
    </select></div>
    <div className="space-y-1"><Label htmlFor={`${prefix}-source`}>Credentials</Label><select id={`${prefix}-source`} value={form.credential_source} disabled={disabled} onChange={event=>changeSource(event.target.value)} className="block min-h-11 w-full min-w-0 rounded-md border bg-background px-3"><option value="byoc">My business account</option><option value="system" disabled={form.provider==='exotel'}>Platform account</option></select></div>
    {form.provider!=='msg91'&&<div className="space-y-1"><Label htmlFor={`${prefix}-account`}>{form.provider==='meta'?'WhatsApp Business Account ID':form.provider==='vonage'?'API key':'Account ID'}</Label><Input className="min-h-11" id={`${prefix}-account`} value={form.account_id} onChange={event=>setForm({...form,account_id:event.target.value})} disabled={disabled}/></div>}
    {!platformMSG91&&<div className="space-y-1"><Label htmlFor={`${prefix}-sender`}>{form.provider==='meta'?'Phone number ID':form.provider==='msg91'||form.provider==='exotel'?'Sender header':'Sender'}</Label><Input className="min-h-11" id={`${prefix}-sender`} value={form.sender_id} onChange={event=>setForm({...form,sender_id:event.target.value})} disabled={disabled}/></div>}
    {platformMSG91&&<p className="text-sm text-muted-foreground">The platform account, registered templates, sender and limits are managed by the operator. Customer credentials are not used.</p>}
    {form.provider==='meta'&&phones.length>0&&<div className="space-y-1"><Label htmlFor={`${prefix}-phone-choice`}>Owned Meta phone number</Label><select id={`${prefix}-phone-choice`} value={form.sender_id} disabled={disabled} onChange={event=>setForm({...form,sender_id:event.target.value})} className="block min-h-11 w-full min-w-0 rounded-md border bg-background px-3"><option value="">Select a phone number</option>{phones.map(phone=><option key={phone.id} value={phone.id}>{phone.display_phone_number||phone.id} ({phone.id})</option>)}</select></div>}
    {form.credential_source==='byoc'&&<>
     <div className="space-y-1"><Label htmlFor={`${prefix}-token`}>{form.provider==='msg91'?'SMS API key':form.provider==='meta'?'Access token':form.provider==='exotel'?'API token':'API secret'}</Label><Input className="min-h-11" id={`${prefix}-token`} type="password" autoComplete="new-password" value={form.token} onChange={event=>setForm({...form,token:event.target.value})} placeholder={view.provider===form.provider&&view.credential_source==='byoc'&&view.secret_configured?.[tokenField]?'Configured (leave blank to retain)':'Enter a new credential'} disabled={disabled}/></div>
     {(form.provider==='meta'||form.provider==='exotel')&&<div className="space-y-1"><Label htmlFor={`${prefix}-signing`}>{form.provider==='exotel'?'API key':'Customer Meta app secret'}</Label><Input className="min-h-11" id={`${prefix}-signing`} type="password" autoComplete="new-password" value={form.signing} onChange={event=>setForm({...form,signing:event.target.value})} disabled={disabled}/></div>}
    </>}
    {form.provider==='msg91'&&(!platformMSG91||view.provider==='msg91'&&view.credential_source==='system')&&<MSG91Fields value={msg91Draft} onChange={setMSG91Draft} disabled={disabled||platformMSG91}/>}
    {form.provider==='exotel'&&<><ExotelFields value={domestic} onChange={setDomestic} disabled={disabled}/>{view.exotel_enabled===false&&<p>Domestic SMS is disabled for this deployment.</p>}</>}
    <div className="flex flex-wrap gap-2"><Button type="button" className="min-h-11" disabled={disabled||metaDisabled} onClick={()=>save()}>Save connection</Button><Button type="button" className="min-h-11" variant="outline" disabled={disabled||metaDisabled||retired||!view.revision||view.readiness==='disconnected'} onClick={validate}>Check configuration</Button><Button type="button" className="min-h-11" variant="outline" disabled={disabled||retired} onClick={()=>save(true)}>Disconnect</Button></div>
    {metaDisabled&&<p>Meta onboarding is disabled for this deployment. Existing connection details remain available.</p>}
    {view.can_manage===false?<p className="text-sm text-muted-foreground">Only an application owner or administrator can change this connection.</p>:!view.writes_enabled&&<p className="text-sm text-muted-foreground">Connection updates are disabled for this deployment. Existing records remain available.</p>}
    {Object.entries(view.facts||{}).filter(([key,value])=>key!=='available_phone_numbers'&&!/msg\s*91/i.test(`${key} ${value}`)).map(([key,value])=><p key={key} className="break-words text-sm">{key.replace(/_/g,' ')}: {value}</p>)}
    {form.provider!=='msg91'&&<a href={form.provider==='meta'?'https://business.facebook.com/latest/whatsapp_manager/phone_numbers/':form.provider==='exotel'?'https://my.exotel.com/':'https://dashboard.nexmo.com/'} target="_blank" rel="noreferrer" className="inline-flex min-h-11 items-center underline">Open provider console</a>}
   </>}
  </CardContent>
 </Card>;
}

export default function ChannelConnections({appId,environmentId,onEnvironmentChange,onChanged,onWhatsAppLoaded}:{appId:string;environmentId:string;onEnvironmentChange:(id:string)=>void;onChanged:()=>Promise<void>;onWhatsAppLoaded?:(view:ChannelConnectionView)=>void}){
 const [environments,setEnvironments]=useState<Environment[]>([]);const [environmentError,setEnvironmentError]=useState('');
 useEffect(()=>{let live=true;environmentsAPI.list(appId).then(rows=>{if(live)setEnvironments(rows||[])}).catch(()=>{if(live)setEnvironmentError('Could not load environments; application default remains selected.')});return()=>{live=false}},[appId]);
 return <div className="min-w-0 space-y-4"><Label htmlFor="messaging-environment">Messaging environment</Label><select id="messaging-environment" className="block min-h-11 w-full min-w-0 rounded-md border bg-background px-3" value={environmentId} onChange={event=>onEnvironmentChange(event.target.value)}><option value="default">Application default</option>{environments.map(env=><option key={env.id} value={env.id}>{env.name}</option>)}</select>{environmentError&&<p role="alert">{environmentError}</p>}{(['whatsapp','sms'] as const).map(channel=><Connection key={`${appId}:${environmentId}:${channel}`} appId={appId} channel={channel} environmentId={environmentId} onChanged={onChanged} onLoaded={channel==='whatsapp'?onWhatsAppLoaded:undefined}/>)}</div>
}
