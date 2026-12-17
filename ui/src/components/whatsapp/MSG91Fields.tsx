import type {MSG91Draft,MSG91BindingDraft} from '../../lib/msg91Connection';
import {Input} from '../ui/input';
import {Label} from '../ui/label';
import {Button} from '../ui/button';

export default function MSG91Fields({value,onChange,disabled}:{value:MSG91Draft;onChange:(value:MSG91Draft)=>void;disabled:boolean}) {
 const update=(index:number,patch:Partial<MSG91BindingDraft>)=>onChange({...value,templates:value.templates.map((binding,i)=>i===index?{...binding,...patch}:binding)});
 const limit=(key:keyof MSG91Draft['limits'],next:string|number)=>onChange({...value,limits:{...value.limits,[key]:next}});
 const add=(purpose:'sms'|'otp')=>onChange({...value,templates:[...value.templates,{purpose,frn_template_id:'',template_id:'',body:'',variables:[]}]});
 return <fieldset disabled={disabled} className="min-w-0 space-y-4 rounded-lg border p-3 sm:p-4">
  <legend className="px-1 font-medium">SMS and OTP templates and limits</legend>
  <p className="text-sm text-muted-foreground">SMS uses approved message templates. OTP uses a separate registered OTP template. Add the purposes your application needs.</p>
  {value.templates.map((binding,index)=>{
   const prefix=`msg91-template-${index}`;
   return <section key={index} className="min-w-0 space-y-3 rounded-lg border p-3" aria-label={`Registered ${binding.purpose.toUpperCase()} template ${index+1}`}>
    <div className="flex flex-wrap items-center justify-between gap-2"><strong>{binding.purpose==='otp'?'OTP template':'SMS template'} {index+1}</strong><Button type="button" variant="outline" className="min-h-11" onClick={()=>onChange({...value,templates:value.templates.filter((_,i)=>i!==index)})}>Remove template {index+1}</Button></div>
    <div className="grid min-w-0 gap-3 sm:grid-cols-2">
     <div className="min-w-0 space-y-1"><Label htmlFor={`${prefix}-purpose`}>Purpose</Label><select id={`${prefix}-purpose`} className="min-h-11 w-full min-w-0 rounded-md border bg-background px-3" value={binding.purpose} onChange={event=>update(index,{purpose:event.target.value as 'sms'|'otp'})}><option value="sms">SMS</option><option value="otp">OTP</option></select></div>
     <div className="min-w-0 space-y-1"><Label htmlFor={`${prefix}-provider-id`}>Registered template ID</Label><Input className="min-h-11" id={`${prefix}-provider-id`} value={binding.template_id} onChange={event=>update(index,{template_id:event.target.value})}/></div>
    </div>
    <div className="space-y-1"><Label htmlFor={`${prefix}-frn-id`}>FreeRange template ID (optional)</Label><Input className="min-h-11" id={`${prefix}-frn-id`} value={binding.frn_template_id} onChange={event=>update(index,{frn_template_id:event.target.value})}/><p className="text-sm text-muted-foreground">Leave blank for the default {binding.purpose==='otp'?'OTP':'inline SMS'} binding. Copy a template ID from Templates to bind that template specifically.</p></div>
    <div className="space-y-1"><Label htmlFor={`${prefix}-body`}>Approved message text</Label><textarea id={`${prefix}-body`} rows={3} maxLength={10000} className="w-full min-w-0 rounded-md border bg-background p-3" value={binding.body} onChange={event=>update(index,{body:event.target.value})}/></div>
    <p className="text-sm text-muted-foreground">Use exact case in placeholders such as {'##NAME##'}.{binding.purpose==='otp'&&<> The code uses {'##OTP##'} automatically; do not add a code variable mapping.</>}</p>
    {binding.variables.map((variable,variableIndex)=>{
     const id=`${prefix}-variable-${variableIndex}`;
     const edit=(patch:{name?:string;source?:string})=>update(index,{variables:binding.variables.map((row,i)=>i===variableIndex?{...row,...patch}:row)});
     return <div key={variableIndex} className="grid min-w-0 items-end gap-2 sm:grid-cols-2">
      <div className="min-w-0 space-y-1"><Label htmlFor={`${id}-name`}>Template variable {variableIndex+1}</Label><Input className="min-h-11" id={`${id}-name`} value={variable.name} onChange={event=>edit({name:event.target.value})}/></div>
      <div className="min-w-0 space-y-1"><Label htmlFor={`${id}-source`}>Message data key {variableIndex+1}</Label><Input className="min-h-11" id={`${id}-source`} value={variable.source} onChange={event=>edit({source:event.target.value})}/></div>
      <Button type="button" variant="outline" className="min-h-11 sm:col-span-2 sm:justify-self-start" aria-label={`Remove variable ${variableIndex+1} from template ${index+1}`} onClick={()=>update(index,{variables:binding.variables.filter((_,i)=>i!==variableIndex)})}>Remove variable</Button>
     </div>;
    })}
    <Button type="button" variant="outline" className="min-h-11" onClick={()=>update(index,{variables:[...binding.variables,{name:'',source:''}]})}>Add variable mapping</Button>
   </section>;
  })}
  <div className="flex flex-wrap gap-2"><Button type="button" variant="outline" className="min-h-11" onClick={()=>add('sms')}>Add SMS template</Button><Button type="button" variant="outline" className="min-h-11" onClick={()=>add('otp')}>Add OTP template</Button></div>
  <p className="text-sm text-muted-foreground">A FreeRange template does not create an approved SMS template. Use the registered template ID and approved message text for your connection.</p>
  <div className="grid min-w-0 gap-3 sm:grid-cols-2">
   {([
    ['messages_per_minute','Messages per minute'],['units_per_minute','SMS segments per minute'],['daily_units','Daily segment limit'],['daily_spend_minor','Daily spend limit (minor currency units)'],['cost_minor_per_unit','Verified cost per segment (minor currency units)'],['max_segments','Maximum segments per message'],
   ] as const).map(([key,label])=><div key={key} className="min-w-0 space-y-1"><Label htmlFor={`msg91-${key}`}>{label}</Label><Input className="min-h-11" id={`msg91-${key}`} type="number" min={1} step={1} value={value.limits[key]} onChange={event=>limit(key,Number(event.target.value))}/></div>)}
   <div className="space-y-1"><Label htmlFor="msg91-currency">Billing currency</Label><Input className="min-h-11" id="msg91-currency" maxLength={3} value={value.limits.currency} onChange={event=>limit('currency',event.target.value.toUpperCase())}/></div>
   <div className="min-w-0 space-y-1"><Label htmlFor="msg91-rate-reference">Provider rate reference</Label><Input className="min-h-11" id="msg91-rate-reference" type="url" placeholder={disabled?'Managed by FreeRange':'https://…'} value={disabled&&/msg91/i.test(value.limits.rate_reference||'')?'':value.limits.rate_reference} onChange={event=>limit('rate_reference',event.target.value)}/></div>
  </div>
  <label htmlFor="msg91-rate-confirmed" className="flex min-h-11 items-center gap-3"><input id="msg91-rate-confirmed" type="checkbox" checked={!!value.limits.rate_verified_at} onChange={event=>limit('rate_verified_at',event.target.checked?new Date().toISOString():'')}/>I confirmed this SMS segment cost.</label>
  <p className="text-sm text-muted-foreground">Capacity and estimated provider spend are separate from FreeRange credits. Actual provider invoices may differ. Configuration checks send no message and do not confirm template approval or handset delivery.</p>
 </fieldset>;
}
