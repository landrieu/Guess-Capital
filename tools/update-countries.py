#!/usr/bin/env python3
"""Rebuilds countries.json and flags/ from open data: python3 tools/update-countries.py

Countries, capitals and flags: https://github.com/mledoze/countries (ODbL licence)
Population: World Bank, indicator SP.POP.TOTL
"""
import hashlib, io, json, pathlib, tarfile, urllib.request

VERSION = 'fb5b2f3f4b1832cc3794ed745e7fc472d6812642'  # commit
ROOT = pathlib.Path(__file__).resolve().parent.parent

def get(url):
    with urllib.request.urlopen(url, timeout=120) as res:
        return res.read()

archive = tarfile.open(fileobj=io.BytesIO(get(f'https://codeload.github.com/mledoze/countries/tar.gz/{VERSION}')))
files = {m.name.split('/', 1)[1]: m for m in archive.getmembers() if m.isfile()}
read = lambda name: archive.extractfile(files[name]).read()

rows = json.loads(get('https://api.worldbank.org/v2/country/all/indicator/SP.POP.TOTL?format=json&mrnev=1&per_page=400'))[1]
population = {row['countryiso3code']: int(row['value']) for row in rows if row['value']}

flags = ROOT / 'flags'
flags.mkdir(exist_ok=True)
for old in flags.glob('*.svg'):
    old.unlink()

source = json.loads(read('countries.json'))
# Independent countries first: a territory that uses the same flag can't be guessed, so it is left out
source.sort(key=lambda c: (not c['independent'], c['name']['common']))
seen, countries = {}, []
for c in source:
    code = c['cca3'].lower()
    name = c['name']['common']
    if not c['capital'] or not c['capital'][0] or c['region'] == 'Antarctic':
        print('left out, no capital:', name)
        continue
    flag = read(f'data/{code}.svg')
    digest = hashlib.sha256(flag).hexdigest()
    if digest in seen:
        print('left out, same flag as', seen[digest] + ':', name)
        continue
    seen[digest] = name
    (flags / f'{code}.svg').write_bytes(flag)
    idd = c.get('idd') or {}
    root, suffixes = idd.get('root') or '', idd.get('suffixes') or []
    countries.append({
        'name': name,
        'capital': c['capital'][0],
        'currencies': [{'code': k, 'name': v['name'], 'symbol': v.get('symbol', '')} for k, v in (c['currencies'] or {}).items()],
        'population': population.get(c['cca3'], 0),
        'region': c['region'],
        'subregion': c['subregion'],
        'latlng': c['latlng'],
        'flag': f'/guess/api/flags/{code}.svg',
        'alpha2Code': c['cca2'],
        'alpha3Code': c['cca3'],
        'callingCodes': [(root + (suffixes[0] if len(suffixes) == 1 else '')).lstrip('+')] if root else [],
    })

countries.sort(key=lambda c: c['name'])
(ROOT / 'countries.json').write_text(json.dumps(countries, ensure_ascii=False, indent=1) + '\n', encoding='utf-8')
print(len(countries), 'countries saved')
