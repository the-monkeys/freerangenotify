import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React } from './ui-render-helper.mjs';

function picker() {
    const state = [], calls = [], chosen = [];
    let index = 0;
    const hooks = { ...React, useEffect() {}, useState(initial) {
        const i = index++;
        if (!(i in state)) state[i] = initial;
        return [state[i], next => { state[i] = typeof next === 'function' ? next(state[i]) : next; }];
    }};
    const Picker = loadUI('components/UserSearchSelect.tsx', {
        react: hooks, '../services/api': {},
        '../hooks/use-user-search': {
            formatUserLabel: u => u.email,
            useUserSearch(key, text, options) {
                const page = options.page || 1;
                calls.push([key, text, page, options.pageSize]);
                const user = {email:'ravi@example.com', user_id:'reader-'+page};
                return {users:[user], totalCount: text ? 1 : 101, loading:false, error:null};
            }
        }
    }).default;
    function render(value='') {
        index = 0;
        const root = Picker({apiKey:'dashboard:books:stage', value, onChange:id=>chosen.push(id)});
        const nodes = [];
        function visit(node) {
            if (Array.isArray(node)) return node.forEach(visit);
            if (!node?.props) return;
            nodes.push(node);
            visit(node.props.children);
        }
        visit(root);
        return nodes;
    }
    return {render,calls,chosen};
}

test('subscriber picker reaches reader 101 and resets on selection',()=>{
    const {render,calls,chosen}=picker();
    let nodes=render();
    for(let n=1;n<=6;n++){
        const next=nodes.find(x=>x.props['aria-label']==='Next subscribers');
        assert.ok(next);
        assert.equal(next.props.disabled,false);
        next.props.onClick();
        nodes=render();
    }
    assert.deepEqual(calls.at(-1),['dashboard:books:stage','',7,15]);
    assert.equal(nodes.find(x=>x.props['aria-label']==='Next subscribers').props.disabled,true);
    nodes.find(x=>x.type==='button' && x.key==='reader-7').props.onClick();
    assert.deepEqual(chosen,['reader-7']);
    render('reader-7');
    assert.equal(calls.at(-1)[2],1);
});

test('search resets the page and the clear action is a keyboard button',()=>{
    const {render,calls,chosen}=picker();
    const nodes=render('reader-1');
    const clear=nodes.find(x=>x.props['aria-label']==='Clear subscriber');
    assert.ok(clear);
    assert.equal(clear.props.type,'button');
    clear.props.onClick();
    assert.deepEqual(chosen,['']);
    nodes.find(x=>x.props['aria-label']==='Next subscribers').props.onClick();
    render().find(x=>x.props.placeholder?.includes('Search by')).props.onChange('Ravi');
    render();
    assert.deepEqual(calls.at(-1),['dashboard:books:stage','Ravi',1,15]);
});

test('old pages, terms and applications are hidden while server search changes',async()=>{
    let data, fetch, debounce='';
    const {useUserSearch}=loadUI('hooks/use-user-search.ts',{
        './use-api-query':{useApiQuery:fn=>{fetch=fn;return {data,loading:false,error:null};}},
        './use-debounce':{useDebounce:()=>debounce},
        '../services/api':{usersAPI:{list:async()=>({users:[{user_id:'iris'}],total_count:1})}},
    });
    const lookup=(scope='cedar',term='',page=1)=>useUserSearch(scope,term,{page,pageSize:15});
    lookup();
    data=await fetch();
    assert.equal(lookup().users[0].user_id,'iris');
    assert.equal(lookup('willow').users.length,0);
    assert.equal(lookup('cedar','',2).users.length,0);
    assert.equal(lookup('cedar','Ravi').users.length,0);
    debounce='Ravi';
    assert.equal(lookup('cedar','Ravi').users.length,0);
});
