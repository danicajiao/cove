# Builds docs/ARCHITECTURE_MAP.html from the code and a schema dump.
#
#   ruby generate.rb <repo-root> <schema.json> <out.html>
#
# Gateway routes come from services/cove-api/cmd/api/main.go, endpoints from
# each service's router and openapi.yaml, table access from the SQL each
# handler reaches, and the app's calls from CoveAPIClient*.swift. schema.json is
# the output of build_db.sh: schema.sql's dump of a freshly built database.
require 'yaml'; require 'json'; require 'time'
root, schema_path, out_path = ARGV
abort 'usage: ruby generate.rb <repo-root> <schema.json> <out.html>' unless out_path
TBL = /\b(directory|catalog|profile)\.([a-z_]+)\b/
WRITE = /\b(INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+(directory|catalog|profile)\.([a-z_]+)/i
SKIP_TBL = %w[schema_migrations]

def spec_ops(path)
  y = YAML.load_file(path)
  ops = []
  (y['paths'] || {}).each do |p, item|
    item.each do |m, op|
      next unless %w[get post put patch delete].include?(m)
      ops << { method: m.upcase, path: p, operationId: op['operationId'], summary: op['summary'],
               deprecated: !!op['deprecated'], tags: op['tags'] || [],
               responses: (op['responses'] || {}).keys.map(&:to_s) }
    end
  end
  { title: y.dig('info', 'title'), version: y.dig('info', 'version'), ops: ops,
    schemas: (y.dig('components', 'schemas') || {}).keys }
end

def go_index(dir)
  funcs = {}; consts = {}
  Dir.glob("#{dir}/**/*.go").reject { |f| f.end_with?('_test.go') || f.include?('/migrations/') }.each do |f|
    src = File.read(f)
    # split top-level declarations
    parts = src.split(/^(?=func |const |var )/)
    parts.each do |part|
      if part =~ /\Afunc (?:\([^)]*\)\s*)?([A-Za-z0-9_]+)/
        (funcs[$1] ||= +'') << part
      elsif part =~ /\A(?:const|var)\s+\(/
        part.scan(/^\s*([A-Za-z0-9_]+)\s*=\s*(`[^`]*`|"[^"\n]*")/m) { |n, v| consts[n] = v }
      elsif part =~ /\A(?:const|var)\s+([A-Za-z0-9_]+)\s*(?:[A-Za-z0-9_.\[\]]+\s*)?=/
        consts[$1] = part
      end
    end
  end
  [funcs, consts]
end

def reach(handler, funcs, consts, depth = 4)
  seen = {}; text = +''; frontier = [handler]
  depth.times do
    nxt = []
    frontier.each do |n|
      next if seen[n]; seen[n] = true
      body = funcs[n] || consts[n]; next unless body
      text << body << "\n"
      body.scan(/\b([A-Za-z_][A-Za-z0-9_]*)\(/).flatten.uniq.each { |t| nxt << t if funcs[t] && !seen[t] }; body.scan(/\b([A-Za-z_][A-Za-z0-9_]*)\b(?!\()/).flatten.uniq.each { |t| nxt << t if consts[t] && !seen[t] }
    end
    frontier = nxt
  end
  text
end

def tables_in(text)
  reads = text.scan(TBL).map { |s, t| "#{s}.#{t}" }.uniq.reject { |t| SKIP_TBL.any? { |x| t.include?(x) } }
  writes = text.scan(WRITE).map { |_, s, t| "#{s}.#{t}" }.uniq
  { reads: (reads - writes).sort, writes: writes.sort }
end

# ── Code ─────────────────────────────────────────────────────────────────────
gw_main = File.read("#{root}/services/cove-api/cmd/api/main.go")
routes = []
gw_main.scan(/(\w+)\s*:=\s*uidProxy\("([^"]+)"/) do |var, svc|
  gw_main.scan(/r\.Handle\("([^"]+)",\s*#{var}\)/) { |p| routes << { prefix: p[0], service: svc } }
end
gw_ops = spec_ops("#{root}/services/cove-api/api/openapi.yaml")[:ops].to_h { |o| ["#{o[:method]} #{o[:path]}", o] }

services = %w[cove-directory cove-catalog cove-user cove-media].map do |svc|
  dir = "#{root}/services/#{svc}"
  main = Dir.glob("#{dir}/cmd/*/main.go").first
  funcs, consts = go_index(dir)
  spec_path = "#{dir}/api/openapi.yaml"
  spec = File.exist?(spec_path) ? spec_ops(spec_path) : { ops: [] }
  ops = spec[:ops].to_h { |o| ["#{o[:method]} #{o[:path]}", o] }
  eps = File.read(main).scan(/r\.(Get|Post|Put|Patch|Delete)\("([^"]+)",\s*([A-Za-z0-9_.]+)(?:\(|\))/).map do |m, p, h|
    key = "#{m.upcase} #{p}"; o = ops[key] || {}
    t = tables_in(reach(h.split('.').last, funcs, consts))
    { m: m.upcase, p: p, h: h.split('.').last, op: o[:operationId], sum: o[:summary], dep: o[:deprecated],
      gw: gw_ops.key?(key), r: t[:reads], w: t[:writes], resp: o[:responses] }
  end
  { name: svc, title: spec[:title], version: spec[:version], eps: eps }
end

# CoveAPIClient is split across extension files (CoveAPIClient+Directory.swift, ...).
ios = Dir.glob("#{root}/apps/ios/Cove/Networking/CoveAPIClient*.swift").sort
         .flat_map { |f| File.read(f).scan(/client\.([a-zA-Z_]+)\(/).flatten }.uniq.sort

# ── Database ─────────────────────────────────────────────────────────────────
dump = JSON.parse(File.read(schema_path))
dump = { 'tables' => dump } if dump.is_a?(Array)

# The map is committed, so the sample rows must come out the same on every
# build. Ids that the database generates (gen_random_uuid) become numbered
# placeholders, the same id getting the same number everywhere so references
# between rows still line up. Timestamps the build itself set (now()) become a
# placeholder too. Ids and dates written out in the migrations or seeds stay.
UUID = /\A\h{8}-\h{4}-\h{4}-\h{4}-\h{12}\z/
STAMP = /\A\d{4}-\d\d-\d\d \d\d:\d\d:\d\d(\.\d+)?[+-]\d\d(:\d\d)?\z/
literal_ids = Dir.glob(["#{root}/services/*/migrations/**/*.sql", "#{root}/seeds/**/*.sql"])
                 .flat_map { |f| File.read(f).scan(/\h{8}-\h{4}-\h{4}-\h{4}-\h{12}/) }.map(&:downcase).to_set
started = dump['started'] && Time.parse(dump['started'])
generated = {}
stable = lambda do |v|
  next v unless v.is_a?(String)
  if v.match?(UUID) && !literal_ids.include?(v.downcase)
    "(generated id #{generated[v.downcase] ||= generated.size + 1})"
  elsif started && v.match?(STAMP) && Time.parse(v) >= started
    '(set when built)'
  else
    v
  end
end

tables = dump['tables'].sort_by { |t| [t['schema'], t['name']] }.map do |t|
  rows = t['data']['rows'].map { |r| r.transform_values(&stable) }
  { s: t['schema'], n: t['name'], cols: t['columns'].map { |x| [x['name'], x['type'], x['nullable'] ? 1 : 0, x['default']] },
    pk: t['pk'] || [], fk: (t['fks'] || []).map { |f| { c: f['cols'], ref: f['ref'], del: f['ondelete'] } },
    trg: t['triggers'] || [], count: t['data']['count'], rows: rows }
end

# No date, commit or branch in the output: the map is committed, so a rebuild
# with nothing new must write the same file.
data = { gateway: { routes: routes }, services: services, tables: tables, ios: ios }
html = File.read(File.join(__dir__, 'template.html'))
File.write(out_path, html.sub('__DATA__') { JSON.generate(data).gsub('</', '<\/') })
puts "wrote #{out_path} (#{services.sum { |s| s[:eps].size }} endpoints, #{tables.size} tables)"
