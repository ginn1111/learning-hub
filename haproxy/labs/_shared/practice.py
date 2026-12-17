import csv
import re
import runpy
import time
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
from run import cli, check, require, wait_for


def snapshot():
    rows = csv.DictReader(cli('show stat').lstrip('# ').splitlines())
    return {r['svname']: (r['status'],int(r['weight']),int(r['scur']))
            for r in rows if r['pxname']=='api' and r['svname'] in ('blue','green')}


def state(color):
    return snapshot()[color][0].split()[0]


def weight(color, value):
    require(color in ('blue','green') and value in (0,100),'Use blue or green and 0 or 100.')
    error = cli(f'set weight api/{color} {value}')
    require(not error,error)


@contextmanager
def hold(blue,get):
    blue.started.clear()
    blue.release.clear()
    with ThreadPoolExecutor(max_workers=1) as pool:
        future = pool.submit(get,'/hold')
        try:
            require(blue.started.wait(1),'Expected first request on blue. Keep the supplied pool order.')
            yield future
        finally:
            blue.release.set()
            check('in-flight request','blue',future.result())
            wait_for(lambda: snapshot()['blue'][2]==0)


def grade(n,root,blue,green,get):
    wait_for(lambda: all(state(c) in ('UP','DRAIN') for c in ('blue','green')))
    if n==5:
        report=runpy.run_path(str(root/'observe.py'))['report']
        version=next(x.split(':',1)[1].strip() for x in cli('show info').splitlines() if x.startswith('Version:'))
        def inspect(label):
            # Compare with the same responses the learner received.
            cache={'show info':cli('show info'),'show stat':cli('show stat')}
            rows=csv.DictReader(cache['show stat'].lstrip('# ').splitlines())
            expected={r['svname']:(r['status'],int(r['weight']),int(r['scur'])) for r in rows
                      if r['pxname']=='api' and r['svname'] in ('blue','green')}
            check(label,(version,expected),report(cache.__getitem__))
        get()
        inspect('after completed request')
        with hold(blue,get):
            weight('green',100)
            weight('blue',0)
            inspect('blue still connected')
        inspect('drained')
    elif n==6:
        commands=[s.strip() for s in (root/'commands.txt').read_text().splitlines()
                  if s.strip() and not s.strip().startswith('#')]
        check('command count',3,len(commands))
        def apply(index,target):
            cmd=commands[index]
            require(re.fullmatch('set server api/blue state (ready|drain|maint)',cmd),'Check the set server syntax.')
            result=cli(cmd)
            require(not result,result)
            wait_for(lambda:state('blue')==target)
            check('blue state',target,state('blue'))
        with hold(blue,get) as request:
            apply(0,'DRAIN')
            check('new traffic',['green']*3,[get() for _ in range(3)])
            check('original still open',True,not request.done())
        check('safe to maintain',0,snapshot()['blue'][2])
        apply(1,'MAINT')
        check('maintenance','green',get())
        apply(2,'UP')
        check('return to rotation',['blue','green'],sorted(set(get() for _ in range(6))))
    else:
        deploy=runpy.run_path(str(root/'deploy.py'))['deploy']
        for case in ('abort','rollback','timeout','success'):
            weight('blue',100)
            weight('green',0)
            green.health=503 if case=='abort' else 200
            green.broken=case=='rollback'
            wait_for(lambda:state('green') in (('DOWN',) if case=='abort' else ('UP','DRAIN')))
            ops=Operations(get,blue,case)
            with hold(blue,get):
                result=deploy(ops)
                print(case,ops.events)
                check('outcome',case,result)
                check('readiness checked',True,'ready' in ops.events)
                check('smoke attempted',case!='abort','smoke' in ops.events)
                check('drain attempted',case in ('success','timeout'),'wait' in ops.events)
                check('stop count',int(case=='success'),ops.events.count('stop'))
                target='blue' if case in ('abort','rollback') else 'green'
                check('final weights',{c:100 if c==target else 0 for c in ('blue','green')},
                      {c:v[1] for c,v in snapshot().items()})
                check('traffic',[target]*3,[get() for _ in range(3)])


class Operations:
    def __init__(self,get,blue,case):
        self.get,self.blue,self.case=get,blue,case
        self.events=[]

    def ready(self,color):
        check('candidate','green',color)
        self.events.append('ready')
        return state(color) in ('UP','DRAIN')

    def weight(self,color,value):
        require('ready' in self.events and self.case!='abort','Expected positive readiness before changing weights.')
        weight(color,value)
        self.events.append((color,value))
        require(any(v[0].startswith('UP') and v[1]>0 for v in snapshot().values()),
                'Expected an active server after each change, got none.')

    def smoke(self):
        check('green-only smoke test',[0,100],[snapshot()[c][1] for c in ('blue','green')])
        self.events.append('smoke')
        return self.get('/smoke')=='green'

    def wait_empty(self,color):
        require('smoke' in self.events and self.case in ('success','timeout') and color=='blue',
                'Drain only after a successful smoke test.')
        self.events.append('wait')
        if self.case=='success':
            self.blue.release.set()
        deadline=time.monotonic()+0.6
        while time.monotonic()<deadline:
            if snapshot()[color][2]==0:
                return True
            time.sleep(.025)
        return False

    def stop(self,color):
        require(color=='blue' and 'wait' in self.events and snapshot()[color][1:]==(0,0),
                'Unsafe stop. Check weight and open sessions first.')
        self.events.append('stop')
