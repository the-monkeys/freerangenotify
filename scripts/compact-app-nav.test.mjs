import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI} from './ui-render-helper.mjs';

test('compact navigation makes room for full labels and retains the active app route',()=>{
  const nav={appID:'cedar',compact:true,more:false,tabHref:id=>'/apps/cedar?tab='+id,moreHref:'/apps/cedar/more'};
  const {AppBottomNavigation}=loadUI('components/navigation/AppNavigation.tsx',{
    './NavigationProvider':{useNavigation:()=>nav,GuardedLink:'a'},
    'react-router-dom':{useSearchParams:()=>[new URLSearchParams('tab=notifications')]},
  });
  const tree=AppBottomNavigation();
  const [primary,more]=tree.props.children;
  assert.equal(primary.length,4);
  assert.equal(more.props.to,nav.moreHref);
  assert.equal(primary[2].props['aria-current'],'page');
  assert.equal(primary[1].props['aria-label'],'Subscribers');
  assert.equal(primary[2].props['aria-label'],'Notifications');
  assert.match(tree.props.className,/minmax.*max-content/);
  nav.compact=false;
  assert.equal(AppBottomNavigation(),null);
});
