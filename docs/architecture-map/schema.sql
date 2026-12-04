-- Dumps every table in the directory, catalog and profile schemas as JSON:
-- columns, primary and foreign keys, triggers, row count and the first four
-- rows in insertion order (values cut at 60 characters, geography left out).
-- Run by build_db.sh against a throwaway database.
CREATE TEMP TABLE t AS SELECT table_schema s, table_name n FROM information_schema.tables
 WHERE table_schema IN ('directory','catalog','profile') AND table_type='BASE TABLE';
CREATE OR REPLACE FUNCTION pg_temp.samp(s text, n text) RETURNS json LANGUAGE plpgsql AS $$
DECLARE r json; c bigint; cols text;
BEGIN
 SELECT string_agg(format('CASE WHEN length(%1$I::text)>60 THEN left(%1$I::text,57)||''…'' ELSE %1$I::text END AS %1$I', column_name), ',' ORDER BY ordinal_position)
   INTO cols FROM information_schema.columns WHERE table_schema=s AND table_name=n AND udt_name NOT IN ('geography','geometry');
 EXECUTE format('SELECT count(*) FROM %I.%I', s, n) INTO c;
 EXECUTE format('SELECT coalesce(json_agg(x),''[]'') FROM (SELECT %s FROM %I.%I ORDER BY ctid LIMIT 4) x', cols, s, n) INTO r;
 RETURN json_build_object('count', c, 'rows', r);
END $$;
SELECT json_agg(json_build_object(
 'schema', t.s, 'name', t.n,
 'comment', obj_description(format('%I.%I',t.s,t.n)::regclass),
 'columns', (SELECT json_agg(json_build_object('name',c.column_name,'type',c.udt_name,'nullable',c.is_nullable='YES','default',c.column_default) ORDER BY c.ordinal_position)
             FROM information_schema.columns c WHERE c.table_schema=t.s AND c.table_name=t.n),
 'pk', (SELECT json_agg(a.attname) FROM pg_index i JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attnum=ANY(i.indkey)
        WHERE i.indrelid=format('%I.%I',t.s,t.n)::regclass AND i.indisprimary),
 'fks', (SELECT json_agg(json_build_object('cols',(SELECT json_agg(attname) FROM pg_attribute WHERE attrelid=co.conrelid AND attnum=ANY(co.conkey)),
         'ref', co.confrelid::regclass::text, 'ondelete', co.confdeltype))
        FROM pg_constraint co WHERE co.conrelid=format('%I.%I',t.s,t.n)::regclass AND co.contype='f'),
 'triggers', (SELECT json_agg(tgname) FROM pg_trigger WHERE tgrelid=format('%I.%I',t.s,t.n)::regclass AND NOT tgisinternal),
 'data', pg_temp.samp(t.s, t.n)
) ORDER BY t.s, t.n) FROM t;
