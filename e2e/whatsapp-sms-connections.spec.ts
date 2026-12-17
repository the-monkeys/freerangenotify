import { openWhatsAppComponents } from './fixtures/whatsapp-compat-page';
import {test,expect} from '@playwright/test';
test.describe('WhatsApp SMS connections',()=>{
 test('switching accounts invalidates provider templates in the same environment',async({page})=>{
 let account='account-a';let revision=1;let templateReads=0;let releaseTemplates!:()=>void;const blockedTemplates=new Promise<void>(resolve=>releaseTemplates=resolve);await page.addInitScript(()=>localStorage.setItem('access_token','fixture-jwt'));await page.route('**/v1/**',async route=>{const path=new URL(route.request().url()).pathname;let data:any={data:[]};if(path==='/v1/admin/me')data={user_id:'owner',phone_verified:true};else if(path==='/v1/apps/channel')data={data:{app_id:'channel',app_name:'Channel',api_key:'dashboard:channel',settings:{}}};else if(path.includes('/channel-connections/')){if(route.request().method()==='PUT'){account=route.request().postDataJSON().account_id;revision++};data={data:{id:'connection',app_id:'channel',environment_id:'default',channel:'whatsapp',provider:'meta',credential_source:'byoc',account_id:account,sender_id:'phone',revision,readiness:'ready',writes_enabled:true,secret_configured:{}}};}else if(path.startsWith('/v1/whatsapp/templates')){templateReads++;if(account==='account-b')await blockedTemplates;data={data:{data:[{id:account,name:account,language:'en_US',category:'UTILITY',status:'APPROVED',components:[]}]}}};await route.fulfill({json:data});});await openWhatsAppComponents(page);await expect(page.getByText('account-a',{exact:true})).toBeVisible();const panel=page.getByTestId('connection-whatsapp');await panel.getByLabel('WhatsApp Business Account ID').fill('account-b');await panel.getByRole('button',{name:'Save connection',exact:true}).click();await expect.poll(()=>templateReads).toBeGreaterThan(1);await expect(page.getByText('account-a',{exact:true})).toHaveCount(0);releaseTemplates();await expect(page.getByText('account-b',{exact:true})).toBeVisible();
 });
 test('embedded signup preserves SDK-selected customer assets',async({page})=>{
 let connected:any;await page.addInitScript(()=>{localStorage.setItem('access_token','fixture-jwt');(window as any).FB={init:()=>{},login:(callback:any)=>{window.dispatchEvent(new MessageEvent('message',{origin:'https://www.facebook.com',data:JSON.stringify({type:'WA_EMBEDDED_SIGNUP',event:'FINISH',data:{waba_id:'waba-second',phone_number_id:'phone-second'}})}));callback({status:'connected',authResponse:{code:'fixture-code'}})}}});await page.route('**/v1/**',async route=>{const path=new URL(route.request().url()).pathname;let data:any={data:[]};if(path==='/v1/admin/me')data={user_id:'owner',phone_verified:true};else if(path==='/v1/apps/channel')data={data:{app_id:'channel',app_name:'Channel',api_key:'dashboard:channel',settings:{}}};else if(path==='/v1/channel-capabilities')data={data:{meta:{manual:true,embedded:true,app_id:'fixture-sdk-app',graph_version:'v23.0'}}};else if(path==='/v1/admin/whatsapp/channel/status')data={data:{connected:false,provider:'meta'}};else if(path==='/v1/admin/whatsapp/connect'){connected=route.request().postDataJSON();data={data:{display_phone:'fixture'}}}else if(path.includes('/channel-connections/'))data={data:{provider:'meta',readiness:'pending',revision:0,writes_enabled:true,secret_configured:{}}};await route.fulfill({json:data});});await openWhatsAppComponents(page);await page.getByRole('button',{name:'Connect with Meta',exact:true}).click();await expect.poll(()=>connected).toBeDefined();expect(connected.waba_id).toBe('waba-second');expect(connected.phone_number_id).toBe('phone-second');
 });
 test('draft save and provider submission show different outcomes',async({page})=>{
  let draft:any=null;let submissions=0;await page.addInitScript(()=>localStorage.setItem('access_token','fixture-jwt'));
  await page.route('**/v1/**',async route=>{const path=new URL(route.request().url()).pathname;let data:any={data:[]};if(path==='/v1/admin/me')data={user_id:'owner',phone_verified:true};else if(path==='/v1/apps/channel')data={data:{app_id:'channel',app_name:'Channel',api_key:'dashboard:channel',settings:{}}};else if(path.includes('/channel-connections/'))data={data:{provider:'meta',readiness:'pending',revision:0,writes_enabled:true,secret_configured:{}}};else if(path.endsWith('/rich-templates/drafts')){draft={...route.request().postDataJSON(),id:'local',updated_at:'2026-10-14T01:00:00Z',approval_state:'draft',providers:{}};data={data:draft};}else if(path.endsWith('/local/submit')){submissions++;draft={...draft,approval_state:'pending'};data={data:draft};}else if(path.includes('/rich-templates/'))data={data:draft?[draft]:[],total:draft?1:0};await route.fulfill({json:data});});
  await openWhatsAppComponents(page);await page.getByRole('button',{name:'New Rich Template',exact:true}).click();await page.locator('select').filter({has:page.locator('option[value="coupon_code"]')}).selectOption('coupon_code');await page.getByPlaceholder('diwali_carousel').fill('fixture_coupon');await page.getByPlaceholder('Hi {{1}}, check these out:').fill('Your discount');await page.getByPlaceholder('DEAL50').fill('DEAL');await page.getByRole('button',{name:'Save draft',exact:true}).click();await expect(page.getByText('Draft saved locally. Not submitted to a provider.',{exact:true})).toBeVisible();expect(submissions).toBe(0);await page.getByRole('button',{name:'Submit for approval',exact:true}).click();await expect(page.getByText('Template submitted for provider approval',{exact:true})).toBeVisible();expect(submissions).toBe(1);
 });
 for(const disconnect of [false,true]) test(`${disconnect?'disconnect':'connect'} then unrelated save preserves connection`,async({page})=>{
 let saved:any;let revision=0;let state='unconfigured';let reads=0;
 await page.addInitScript(()=>localStorage.setItem('access_token','fixture-jwt'));
 await page.route('**/v1/**',async route=>{const url=new URL(route.request().url());const path=url.pathname.replace(/^\/v1/,'').replace(/\/$/,'');let data:any={success:true,data:[]};
 if(path==='/admin/me')data={user_id:'owner',full_name:'Fixture',email:'owner@example.test',phone_verified:true};
 else if(path==='/apps/channel') {reads++;data={data:{app_id:'channel',role:'owner',app_name:'Channel test',api_key:'dashboard:channel',updated_at:`2026-10-14T0${reads}:00:00Z`,settings:{rate_limit:1000}}};}
 else if(path==='/apps/channel/settings'){saved=route.request().postDataJSON();data={success:true};}
 else if(path.includes('/channel-connections/')){if(route.request().method()==='PUT'){revision++;state=route.request().postDataJSON().disconnect?'disconnected':'pending'};data={data:{id:'fixture',app_id:'channel',environment_id:'default',channel:path.endsWith('/sms')?'sms':'whatsapp',provider:'msg91',credential_source:'system',sender_id:'FRNAPP',revision,readiness:state,writes_enabled:true,secret_configured:{}}};}
 await route.fulfill({json:data});});
 await page.goto('/apps/channel?tab=settings');
 const panel=page.getByTestId('connection-sms');await expect(panel).toBeVisible();
 if(disconnect)await panel.getByRole('button',{name:'Disconnect',exact:true}).click();else{await expect(panel.getByLabel('Credentials')).toHaveValue('system');await panel.getByRole('button',{name:'Save connection',exact:true}).click();}
 await expect(panel.getByText(disconnect?'disconnected':'pending',{exact:true})).toBeVisible();
 const core=page.getByRole('button',{name:'Core Settings',exact:true});await expect(core).toBeVisible();if(await core.getAttribute('aria-expanded')!=='true')await core.click();await page.getByLabel('Rate Limit (requests/hour)').fill('900');await page.getByRole('button',{name:'Save Configuration',exact:true}).click();await expect.poll(()=>saved).toBeDefined();expect(saved).not.toHaveProperty('whatsapp_config');expect(saved).not.toHaveProperty('sms_config'); expect(revision).toBe(1);
 });
 test('environment selection persists across tabs and reload',async({page})=>{
  const environments: string[] = [];
  await page.addInitScript(()=>localStorage.setItem('access_token','fixture-jwt'));
  await page.route('**/v1/**',async route=>{
   const url = new URL(route.request().url());
   let data: unknown = {data:[]};
   if(url.pathname==='/v1/admin/me') data={user_id:'owner',phone_verified:true};
   else if(url.pathname==='/v1/apps/channel') data={data:{app_id:'channel',role:'owner',app_name:'Channel',api_key:'dashboard:channel',settings:{}}};
   else if(url.pathname.endsWith('/environments')) data={data:[{id:'prod',name:'production',api_key:'dashboard:channel:prod'}]};
   else if(url.pathname.includes('/channel-connections/')){
    environments.push(url.searchParams.get('environment_id')||'default');
    data={data:{provider:'msg91',readiness:'pending',revision:0,writes_enabled:true,secret_configured:{}}};
   }
   await route.fulfill({json:data});
  });
  await page.goto('/apps/channel?tab=environments');
  await page.getByRole('button',{name:'Switch to production',exact:true}).click();
  await expect(page).toHaveURL(/environment=prod/);
  await page.getByRole('link',{name:'Settings',exact:true}).click();
  await expect(page.getByRole('button',{name:'WhatsApp: Upcoming',exact:true})).toBeDisabled();
  await expect.poll(()=>environments).toEqual(['prod']);
  await page.reload();
  await expect.poll(()=>environments).toEqual(['prod','prod']);
  await expect(page).toHaveURL(/environment=prod/);
 });
});
