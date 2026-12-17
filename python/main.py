import argparse, collections, datetime as dt, json, re
from pathlib import Path
from openpyxl import load_workbook
from validate_json import validate, TABLES

SHAK_NAME='2026 Shakopee Flag Football'
SHAK_TEAMS=['K1-T1-Lime Green','Flowers K-1st-T2-Green','K1-T3-Blue','K1-T4-Red','K1-T5-Black','2nd-3rd-T1-Neon Bolts','2nd-3rd-T2-Grey','2nd-3rd-T3-Hunter Green (Mean Green)','2nd-3rd-T4-Light Blue','2nd-3rd-T5-White','2nd-3rd-T6-Purple','2nd-3rd-T7-Orange','2nd-3rd-T8-Yellow','Girls 4th-5th-T1-Pink','Girls 4th-5th-T2-Purple','Girls 4th-5th-T3-Red','Girls 6th-8th-T1-Black','Girls 6th-8th-T2-Lime Green','Girls 6th-8th-T3-Orange']
SHAK_DIVS={'K-1st Grade Flag':('K-1',(5,7)), 'K-1':('K-1',(5,7)), '2nd-3rd Grade Flag':('2nd-3rd',(7,9)), '2nd-3rd':('2nd-3rd',(7,9)), 'Girls Flag 4th-5th':('Girls 4-5',(9,11)), 'Girls 4-5':('Girls 4-5',(9,11)), 'Girls Flag 6th-8th':('Girls 6-8',(11,14)), 'Girls 6-8':('Girls 6-8',(11,14))}
ALIASES={'K-1':{'Lime Green':1,'Green':2,'Blue':3,'Red':4,'Black':5},'2nd-3rd':{'Neon':6,'Grey':7,'Green':8,'Light Blue':9,'Blue':9,'White':10,'Purple':11,'Orange':12,'Yellow':13},'Girls 4-5':{'Pink':14,'Purple':15,'Red':16},'Girls 6-8':{'Black':17,'Lime Green':18,'Orange':19}}
DIV_RE=re.compile(r'\d+U(?: - Girls)?|Girls Varsity')

# Keep GitHub's two existing manual display-name corrections reproducible.
DISPLAY_NAMES={'Grind 10U White':'Grind White','Grind 10U Black':'Grind Black'}

def is_boys_division(label):
    # The source labels girls divisions explicitly; otherwise ordinary U/grade
    # divisions are treated as boys/open, following the Shakopee SQL seed.
    if 'girls' in label.casefold():return False
    if label in ('K-1','2nd-3rd') or re.fullmatch(r'\d+U',label):return True
    raise ValueError(f'Unknown team division: {label!r}')

def clean(v): return re.sub(r'\s+',' ',str(v)).strip()
def strip_seed(v): return re.sub(r'^\[\d+\]\s*','',clean(v))
def num(v):
    if not isinstance(v,(int,float)) or isinstance(v,bool) or int(v)!=v or v<0: raise ValueError(f'Invalid nonnegative integer: {v!r}')
    return int(v)
def dump(path,obj): path.write_text(json.dumps(obj,indent=2,ensure_ascii=False,allow_nan=False)+'\n',encoding='utf-8')

def convert(source,out,include_referees=False):
    out.mkdir(parents=True,exist_ok=True)
    tables={k:[] for k in TABLES}
    indexes={k:{} for k in ('tournaments','teams','divisions','dates')}; div_labels={}; team_div_labels={}; provenance=[]; notes=[]; counts={}; fields={}; cross_seen={}; standings=set(); game_team_keys=set()
    def entity(table,key,attrs):
        ids={'tournaments':'tourid','teams':'tid','divisions':'divid','dates':'dateid'}
        if key not in indexes[table]:
            i=len(tables[table])+1;indexes[table][key]=i;tables[table].append({ids[table]:i,**attrs})
        return indexes[table][key]
    def division(label,ages):
        i=entity('divisions',label,dict(min_age=ages[0],max_age=ages[1]));div_labels[i]=label;return i
    def team(name,label,shak=False):
        if shak:
            if name in SHAK_TEAMS:return SHAK_TEAMS.index(name)+1
            return ALIASES[label][name]
        name=strip_seed(name)
        # Explicit suffixes in Great Lakes are redundant with the team division.
        name=re.sub(r'\s+\d+U$','',name,flags=re.I).strip()
        # Keep division in the identity key, not in the display name.
        # Source-embedded identifiers (e.g. Grind 8U White) remain intact.
        key=(name.casefold(),label)
        i=entity('teams',key,{'name':DISPLAY_NAMES.get(name,name),'is_boy':is_boys_division(label)});team_div_labels[i]=label;return i
    def event(name):return entity('tournaments',name,{'name':name})
    def ages(label):
        if label=='Girls Varsity':return (None,None)
        if '/' in label:return (None,max(map(int,re.findall(r'\d+',label))))
        return (None,int(re.match(r'\d+',label).group()))
    def field_code(tid,value):
        if value is None:return None
        if isinstance(value,(int,float)):return num(value)
        key=clean(value); m=fields.setdefault(tid,{})
        if key in m:return m[key]
        # Preserve straightforward field numbers; encode lettered subfields separately.
        n=re.search(r'(?:Field\s*|F)(\d+)(?:-?([A-Z]))?$',key,re.I)
        if not n: return None
        code=int(n.group(1)) if not n.group(2) else 100+int(n.group(1))*10+ord(n.group(2).upper())-64
        if code in m.values(): raise ValueError(f'Field code collision: {key}')
        m[key]=code;return code
    def date_id(day):
        value=dt.date.fromisoformat(day)
        return entity('dates',value,{'day':value.day,'month':value.month,'year':value.year})
    def add_game(tid,div,day,field,ref,home,away,hs,as_,src):
        if home==away:raise ValueError(f'Self-match: {src}')
        i=len(tables['games'])+1
        tables['games'].append(dict(gameid=i,field=field,referee=ref,divid=div,dateid=date_id(day),tourid=tid,home_team_id=home,away_team_id=away))
        tables['stats'] += [dict(gameid=i,tid=home,score=num(hs)),dict(gameid=i,tid=away,score=num(as_))]
        provenance.append(dict(gameid=i,sources=[src]));game_team_keys.update((home,away));return i
    files=sorted(source.glob('*.xlsx'));shak=[p for p in files if 'Shakopee' in p.name];others=[p for p in files if p.name.endswith('Standings_and_Results.xlsx')]
    if len(shak)!=1 or len(others)!=7: raise ValueError('Expected one Shakopee and seven standings/results workbooks; use the supplied folder.')
    p=shak[0];tid=event(SHAK_NAME)
    for index,n in enumerate(SHAK_TEAMS,1):
        label= 'K-1' if index<=5 else '2nd-3rd' if index<=13 else 'Girls 4-5' if index<=16 else 'Girls 6-8'
        i=entity('teams',('Shakopee',n),{'name':n,'is_boy':is_boys_division(label)})
        team_div_labels[i]=label
        # Shakopee roster is explicit even if a team has no completed game.
        standings.add((tid,i))
    for label,ag in dict(SHAK_DIVS.values()).items():division(label,ag)
    w=load_workbook(p,data_only=True);s=w['game_export_20-08-2026_0847'];day=None; before=len(tables['games'])
    for row,r in enumerate(s.values,1):
        if isinstance(r[0],dt.datetime):day=r[0].date().isoformat()
        if not isinstance(r[1],dt.time) or not isinstance(r[4],str) or not isinstance(r[6],str):continue
        if not isinstance(r[5],(int,float)) or not isinstance(r[7],(int,float)):
            notes.append({'source':p.name,'row':row,'issue':'Unscored game excluded'});continue
        label,ag=SHAK_DIVS[r[2]];h=team(r[4],label,True);a=team(r[6],label,True)
        # No personal referee names included in the shareable seed. Retain null for unknown.
        add_game(tid,division(label,ag),day,field_code(tid,r[3]),(clean(r[8]) if include_referees and r[8] not in (None,'Forfeit','N/A') else None),h,a,r[5],r[7],dict(file=p.name,sheet=s.title,row=row,time=str(r[1]),field_label=r[3],source_division=r[2],home_label=r[4],away_label=r[6]))
    counts[p.name]={'source_game_rows':len(tables['games'])-before,'new_games':len(tables['games'])-before}
    for p in others:
        s=load_workbook(p,data_only=True).active;name=clean(s['A1'].value).replace('Ultimare','Ultimate')
        if name=='Great Lakes Rivals 7on7 Takeover':name='2026 '+name
        tid=event(name);great='Great Lakes' in name; label=None;mode=None; block=None; first_heading=True; before=len(tables['games']);raw=0; bracket_winners={}
        for row,r in enumerate(s.values,1):
            if not any(v is not None for v in r):continue
            a=r[0]
            if isinstance(a,str) and DIV_RE.fullmatch(a) and all(v is None for v in r[1:]):
                label=a
                if first_heading or mode=='games':block=a;first_heading=False
                mode='heading';continue
            if a=='Team' and r[1]=='W':mode='standings';continue
            if a=='GameNumber':mode='games';continue
            if mode=='standings' and isinstance(a,str) and isinstance(r[1],(int,float)):
                standings.add((tid,team(a,label)));continue
            if mode!='games' or not isinstance(a,(float,int)):continue
            raw+=1
            if not isinstance(r[1],dt.datetime):raise ValueError((p.name,row,'missing date'))
            hn,an=strip_seed(r[3]),strip_seed(r[5]); hl=al=block
            # The younger Ultimate Warfare finals reference semifinal winners instead of team names.
            if hn.startswith('Bracket Winner ') or an.startswith('Bracket Winner '):
                raw_names=(hn,an)
                hn=bracket_winners[(block,hn)] if hn.startswith('Bracket Winner ') else hn
                an=bracket_winners[(block,an)] if an.startswith('Bracket Winner ') else an
                notes.append({'file':p.name,'row':row,'issue':'Bracket placeholders resolved from scored semifinals','original':raw_names,'resolved':[hn,an]})
            if re.match(r'^\[\d+\]',clean(r[3])) and re.match(r'^\[\d+\]',clean(r[5])) and r[4]!=r[6]:
                bracket_winners[(block,f'Bracket Winner B{num(r[0])}')]=hn if r[4]>r[6] else an
            if great:
                for name_,side in [(hn,'h'),(an,'a')]:
                    m=re.search(r'\b(\d+U)$',name_)
                    if m:
                        if side=='h':hl=m.group(1)
                        else:al=m.group(1)
            h=team(hn,hl);a_id=team(an,al); glabel=block if hl==al else '/'.join(sorted((hl,al),key=lambda x:int(re.match(r'\d+',x).group())))+' crossover'
            src=dict(file=p.name,sheet=s.title,row=row,time=r[1].isoformat(),field_label=r[2],source_division=block,home_label=clean(r[3]),away_label=clean(r[5]),source_game_number=num(r[0]))
            f=field_code(tid,r[2]); d=division(glabel,ages(glabel)); day=r[1].date().isoformat()
            if great and hl!=al:
                key=(tid,r[1].isoformat(),tuple(sorted(((h,num(r[4])),(a_id,num(r[6]))))))
                if key in cross_seen:
                    i=cross_seen[key];provenance[i-1]['sources'].append(src)
                    prior=tables['games'][i-1]
                    if prior['field']!=f:
                        prior['field']=None;notes.append({'gameid':i,'issue':'Conflicting field labels in duplicate cross-division listings; field set null'})
                    continue
            i=add_game(tid,d,day,f,None,h,a_id,r[4],r[6],src)
            if great and hl!=al:cross_seen[key]=i
        counts[p.name]={'source_game_rows':raw,'new_games':len(tables['games'])-before}
    # Registers: one row per team/tournament, even if the team played many games.
    # Standings and the Shakopee roster also capture registered teams without scores.
    appearances={(g['tourid'],i) for g in tables['games'] for i in (g['home_team_id'],g['away_team_id'])}
    tables['registers']=[{'tid':i,'tourid':t} for t,i in sorted(appearances|standings)]
    validate(tables)
    category={r['tid']:r['is_boy'] for r in tables['teams']}
    # Validate every team's category using its source division, not its name.
    for i,label in team_div_labels.items():
        if category[i]!=is_boys_division(label):raise ValueError(f'Category mismatch for team {i}')
    for g,p in zip(tables['games'],provenance):
        label=div_labels[g['divid']]
        # Crossover records involve age groups, not boys/girls crossovers.
        expected=False if 'girls' in label.casefold() else True
        if category[g['home_team_id']]!=expected or category[g['away_team_id']]!=expected:
            raise ValueError(f'Game category does not match source division: {p}')
    # Event-level summary counts unique registrations and completed games.
    gender_by_event=[]
    for t in tables['tournaments']:
        tid=t['tourid']
        teams=collections.Counter(category[r['tid']] for r in tables['registers'] if r['tourid']==tid)
        games=collections.Counter(category[g['home_team_id']] for g in tables['games'] if g['tourid']==tid)
        gender_by_event.append({'tourid':tid,'tournament':t['name'],'boys_open_registrations':teams[True],
                                'girls_registrations':teams[False],'boys_open_games':games[True],
                                'girls_games':games[False],'has_both':bool(teams[True] and teams[False])})
    # Preserve standings-only teams in Teams.
    ids={k:{r[col] for r in tables[k]} for k,col in [('tournaments','tourid'),('teams','tid'),('divisions','divid'),('games','gameid')]}
    for k,v in ids.items():assert len(v)==len(tables[k])
    score_by=collections.defaultdict(list)
    for r in tables['stats']:
        assert r['gameid'] in ids['games'] and r['tid'] in ids['teams'];score_by[r['gameid']].append(r['tid'])
    for g in tables['games']:
        assert g['divid'] in ids['divisions'] and g['tourid'] in ids['tournaments'] and g['home_team_id'] in ids['teams'] and g['away_team_id'] in ids['teams']
        assert sorted(score_by[g['gameid']])==sorted([g['home_team_id'],g['away_team_id']])
    assert sum(x['new_games'] for x in counts.values())==len(tables['games'])
    for k,v in tables.items():dump(out/f'{k}.json',v)
    dump(out/'game_provenance.json',provenance)
    report={'record_counts':{k:len(v) for k,v in tables.items()},'files':counts,'duplicate_crossover_rows_removed':sum(x['source_game_rows']-x['new_games'] for x in counts.values()),'validation':'PASS: exact SQL column names, unique primary keys, unique valid calendar dates, all foreign keys resolve, team categories agree with division headings, every game team is registered, exactly two scores per game with correct team IDs','null_fields':sum(g['field'] is None for g in tables['games']),'null_referees':sum(g['referee'] is None for g in tables['games']),'division_labels':div_labels,'team_division_labels':team_div_labels,'category_counts':{'boys_open_teams':sum(category.values()),'girls_teams':len(category)-sum(category.values())},'category_by_tournament':gender_by_event,'registration_basis':'Unique union of scored game appearances, tournament standings, and explicit Shakopee team roster; no duplicate team/tournament pairs','field_codes_by_tournament':fields,'standings_team_event_pairs_without_games':[{'tourid':t,'tid':i} for t,i in sorted(standings-appearances)],'notes':notes,'assumptions':['Shakopee: use completed games in main export, not overlapping Revised/Sheet1 schedules. Carry forward October 3 date through blank/Champ cells. Shakopee grade-age mapping and team order match existing SQL seed. October short names mapped to existing SQL seed (Blue and Light Blue in 2nd-3rd both map to Light Blue).','Tournament standings rows are used for team discovery, not scores; scores come from game listings only.','Teams.is_boy is false for explicitly labeled girls divisions (including Girls Varsity and Shakopee girls grades), true for other age/grade divisions following the SQL seed convention. True denotes boys/open, not independently verified athlete gender.','Dates are unique calendar days across every tournament; first-seen IDs preserve Shakopee date IDs 1–4. Games reference dateid, not a date string.','Team identity: case-insensitive exact name plus age/girls division; preserve color variants; do not merge uncertain aliases. Display names omit converter-added division suffixes; original source identifiers (including Shakopee seed names and meaningful embedded age identifiers) are retained, except two existing GitHub display-name corrections. Resolve teams by tid, not name.','U divisions: max_age is numeric label, not verified eligibility; min_age unknown (null). Girls Varsity ages unknown. Distinct division IDs preserve labels via this report only. Crossover categories retain separate IDs.','Ultimate Warfare exports kept as separate tournament sessions because dates differ. Great Lakes title year inferred from game dates.','Tournament field labels encoded as integers (simple field numbers unchanged; lettered codes 100+10*number+letter position); duplicate crossovers with conflicting field labels use null.','Tournament exports do not designate home/away; first listed team is home for schema purposes.',('Shakopee Ref #1 retained except Forfeit/N/A; tournament referee data unavailable.' if include_referees else 'Referees omitted (null) to avoid publishing personal names; no contact or player data exported. Use --include-referees only for an approved private dataset.'), 'Younger Ultimate Warfare bracket placeholders resolved using winners of scored semifinal games B1 and B2.','Output is a complete replacement seed, not an append to existing data. Do not run current DROP TABLE migration against a populated database.']}
    dump(out/'validation_report.json',report);print(json.dumps(report['record_counts'],indent=2));print('source game rows',sum(v['source_game_rows'] for v in counts.values()))

if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('source',type=Path);parser.add_argument('output',type=Path);parser.add_argument('--include-referees',action='store_true',help='Include Shakopee Ref #1 in approved private exports');args=parser.parse_args();convert(args.source,args.output,args.include_referees)
