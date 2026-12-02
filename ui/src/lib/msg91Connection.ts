import type {MSG91ConnectionConfig,MSG91TemplateBinding} from '../services/api';

export interface MSG91BindingDraft extends Omit<MSG91TemplateBinding,'variables'> {
 variables:{name:string;source:string}[];
}
export interface MSG91Draft {
 templates:MSG91BindingDraft[];
 limits:MSG91ConnectionConfig['limits'];
}

export function msg91DraftFromConfig(config?:MSG91ConnectionConfig):MSG91Draft {
 return {
  templates:(config?.templates||[]).map(binding=>({...binding,frn_template_id:binding.frn_template_id||'',variables:Object.entries(binding.variables||{}).map(([name,source])=>({name,source}))})),
  limits:{messages_per_minute:0,units_per_minute:0,daily_units:0,daily_spend_minor:0,cost_minor_per_unit:0,currency:'INR',max_segments:3,rate_reference:'',rate_verified_at:'',...config?.limits},
 };
}

export function msg91ConfigFromDraft(draft:MSG91Draft):MSG91ConnectionConfig {
 if(!draft.templates.length)throw new Error('Add a registered SMS or OTP template.');
 const bound=new Set<string>();
 const templates=draft.templates.map((binding,index)=>{
  const purpose=binding.purpose;
  if(purpose!=='sms'&&purpose!=='otp')throw new Error('Choose SMS or OTP for each registered template.');
  const template_id=binding.template_id.trim(),frn_template_id=binding.frn_template_id.trim();
  if(!/^[A-Za-z0-9_-]{1,128}$/.test(template_id))throw new Error(`Enter the registered SMS or OTP template ID for template ${index+1}.`);
  if(!binding.body.trim())throw new Error(`Copy the approved message text for template ${index+1}.`);
  const key=JSON.stringify([purpose,frn_template_id]);
  if(bound.has(key))throw new Error('Duplicate SMS/OTP mapping. Each purpose and FreeRange template can have one registered SMS or OTP binding.');
  bound.add(key);
  const variables:Record<string,string>={};
  for(const row of binding.variables){
   const name=row.name.trim(),source=row.source.trim();
   if(!name||!source)throw new Error('Complete both the template variable name and message data key.');
   if(Object.prototype.hasOwnProperty.call(variables,name))throw new Error(`Duplicate variable ${name}. Variable names are case-sensitive.`);
   Object.defineProperty(variables,name,{value:source,enumerable:true,writable:true,configurable:true});
  }
  return {purpose,frn_template_id,template_id,body:binding.body,variables};
 });
 const limits={...draft.limits};
 for(const key of ['messages_per_minute','units_per_minute','daily_units','daily_spend_minor','cost_minor_per_unit','max_segments'] as const){
  if(!Number.isSafeInteger(limits[key])||limits[key]<1)throw new Error('Complete positive whole-number SMS capacity and spend limits.');
 }
 if(limits.messages_per_minute>200||limits.max_segments>10)throw new Error('Use at most 200 messages per minute and 10 segments per message.');
 if(!/^[A-Z]{3}$/.test(limits.currency)||!limits.rate_reference||!limits.rate_verified_at)throw new Error('Confirm the provider currency, rate reference and segment cost.');
 return {templates,limits};
}
