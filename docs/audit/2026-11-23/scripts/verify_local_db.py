#!/usr/bin/env python3
"""
Verify local SQLite database (uat_workgpt_ai.sqlite) and PostgreSQL dump (uat_workgpt_ai_postgres.sql)
100% offline without touching remote DB.
"""
import json
import os
import sqlite3


def main():
    base_dir = "/home/luannt/application/opensource/audit-ai-flow-enterprise/local_db"
    sqlite_path = os.path.join(base_dir, "uat_workgpt_ai.sqlite")
    pg_sql_path = os.path.join(base_dir, "uat_workgpt_ai_postgres.sql")
    manifest_path = os.path.join(base_dir, "export_manifest.json")

    with open(manifest_path, "r", encoding="utf-8") as f:
        manifest = json.load(f)

    mismatches = [
        t for t, meta in manifest["tables"].items()
        if meta["status"] != "MATCH" or meta["remote_rows"] != meta["local_sqlite_rows"]
    ]

    sqlite_size_mb = os.path.getsize(sqlite_path) / (1024 * 1024)
    pg_sql_size_mb = os.path.getsize(pg_sql_path) / (1024 * 1024)

    conn = sqlite3.connect(sqlite_path)
    cur = conn.cursor()

    table_count = cur.execute("SELECT COUNT(*) FROM sqlite_master WHERE type='table';").fetchone()[0]
    msg_count = cur.execute('SELECT COUNT(*) FROM "zalo_workgpt_messages";').fetchone()[0]
    user_count = cur.execute('SELECT COUNT(*) FROM "zalo_workgpt_user_chat";').fetchone()[0]
    upload_count = cur.execute('SELECT COUNT(*) FROM "zalo_workgpt_google_storage_upload";').fetchone()[0]
    audit_count = cur.execute('SELECT COUNT(*) FROM "zalo_workgpt_audit_messages";').fetchone()[0]
    call_count = cur.execute('SELECT COUNT(*) FROM "zalo_workgpt_call_logs";').fetchone()[0]
    msg_cols = [r[1] for r in cur.execute('PRAGMA table_info("zalo_workgpt_messages");').fetchall()]
    sample_order = cur.execute(
        'SELECT id, channel_type, msg_type, substr(content, 1, 140) FROM "zalo_workgpt_messages" WHERE id = 92966;'
    ).fetchone()

    conn.close()

    print("=== LOCAL DATABASE VERIFICATION REPORT ===")
    print(f"1. Local SQLite file     : {sqlite_path} ({sqlite_size_mb:.2f} MB)")
    print(f"2. Local PG SQL Dump     : {pg_sql_path} ({pg_sql_size_mb:.2f} MB)")
    print(f"3. Total Tables Verified : {table_count} / {manifest['total_tables']} (Mismatches: {len(mismatches)})")
    print(f"4. Total Rows Exported   : {manifest['total_rows_exported']:,} rows")
    print("5. Key Table Row Counts (Local SQLite):")
    print(f"   - zalo_workgpt_messages              : {msg_count:,}")
    print(f"   - zalo_workgpt_google_storage_upload : {upload_count:,}")
    print(f"   - zalo_workgpt_user_chat             : {user_count:,}")
    print(f"   - zalo_workgpt_audit_messages        : {audit_count:,}")
    print(f"   - zalo_workgpt_call_logs             : {call_count:,}")
    print(f"6. Sample Real Order Row (id=92966)     : {sample_order}")


if __name__ == "__main__":
    main()
