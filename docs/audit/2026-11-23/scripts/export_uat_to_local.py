#!/usr/bin/env python3
"""
Read-only exporter for uat_workgpt_ai -> local SQLite (uat_workgpt_ai.sqlite) + local PostgreSQL dump (uat_workgpt_ai_postgres.sql).
Uses pure Python standard library (socket, struct, sqlite3) in strict READ ONLY transaction mode on source DB.
"""
import base64
import hashlib
import hmac
import json
import os
import socket
import sqlite3
import struct
import sys
import time


def load_env(env_path: str) -> dict:
    cfg = {}
    if os.path.exists(env_path):
        with open(env_path, "r", encoding="utf-8") as f:
            for line in f:
                line = line.strip()
                if not line or line.startswith("#") or "=" not in line:
                    continue
                k, v = line.split("=", 1)
                cfg[k.strip()] = v.strip()
    return cfg


class PGWireClient:
    def __init__(self, host: str, port: int, user: str, password: str, database: str):
        self.host = host
        self.port = port
        self.user = user
        self.password = password
        self.database = database
        self.sock = None

    def connect(self):
        self.sock = socket.create_connection((self.host, self.port), timeout=60)
        params = (
            b"user\x00" + self.user.encode("utf-8") + b"\x00"
            b"database\x00" + self.database.encode("utf-8") + b"\x00"
            b"client_encoding\x00UTF8\x00\x00"
        )
        startup_len = 4 + 4 + len(params)
        self.sock.sendall(struct.pack("!II", startup_len, 196608) + params)

        while True:
            msg_type, payload = self._read_msg()
            if msg_type == b"R":
                auth_type = struct.unpack("!I", payload[:4])[0]
                if auth_type == 0:
                    continue
                elif auth_type == 3:
                    pw = self.password.encode("utf-8") + b"\x00"
                    self._send_msg(b"p", pw)
                elif auth_type == 5:
                    salt = payload[4:8]
                    h1 = hashlib.md5(self.password.encode("utf-8") + self.user.encode("utf-8")).hexdigest().encode("ascii")
                    h2 = hashlib.md5(h1 + salt).hexdigest().encode("ascii")
                    pw = b"md5" + h2 + b"\x00"
                    self._send_msg(b"p", pw)
                elif auth_type == 10:
                    self._scram_auth()
                else:
                    raise RuntimeError(f"Unsupported auth type: {auth_type}")
            elif msg_type == b"Z":
                break
            elif msg_type == b"E":
                raise RuntimeError(f"PG connect error: {self._parse_error(payload)}")

        # Enforce strict READ ONLY session so remote DB can NEVER be modified
        self.query("SET SESSION CHARACTERISTICS AS TRANSACTION READ ONLY;")

    def _scram_auth(self):
        c_nonce = base64.b64encode(os.urandom(18)).decode("ascii")
        client_first_bare = f"n=,r={c_nonce}"
        client_first = f"n,,{client_first_bare}".encode("utf-8")
        mech = b"SCRAM-SHA-256\x00" + struct.pack("!I", len(client_first)) + client_first
        self._send_msg(b"p", mech)

        msg_type, payload = self._read_msg()
        if msg_type != b"R" or struct.unpack("!I", payload[:4])[0] != 11:
            raise RuntimeError("Expected SASLContinue")
        server_first = payload[4:].decode("utf-8")
        parts = dict(item.split("=", 1) for item in server_first.split(","))
        s_nonce = parts["r"]
        salt = base64.b64decode(parts["s"])
        iters = int(parts["i"])

        salted_pw = hashlib.pbkdf2_hmac("sha256", self.password.encode("utf-8"), salt, iters)
        client_key = hmac.new(salted_pw, b"Client Key", hashlib.sha256).digest()
        stored_key = hashlib.sha256(client_key).digest()
        client_final_without_proof = f"c=biws,r={s_nonce}"
        auth_msg = f"{client_first_bare},{server_first},{client_final_without_proof}".encode("utf-8")
        client_sig = hmac.new(stored_key, auth_msg, hashlib.sha256).digest()
        proof = bytes(a ^ b for a, b in zip(client_key, client_sig))
        client_final = f"{client_final_without_proof},p={base64.b64encode(proof).decode('ascii')}".encode("utf-8")
        self._send_msg(b"p", client_final)

        msg_type, payload = self._read_msg()
        if msg_type == b"R" and struct.unpack("!I", payload[:4])[0] == 12:
            msg_type, payload = self._read_msg()
        if msg_type != b"R" or struct.unpack("!I", payload[:4])[0] != 0:
            raise RuntimeError("SCRAM auth failed")

    def _send_msg(self, msg_type: bytes, payload: bytes):
        self.sock.sendall(msg_type + struct.pack("!I", 4 + len(payload)) + payload)

    def _recv_exact(self, n: int) -> bytes:
        buf = bytearray()
        while len(buf) < n:
            chunk = self.sock.recv(n - len(buf))
            if not chunk:
                raise ConnectionError("Socket closed")
            buf.extend(chunk)
        return bytes(buf)

    def _read_msg(self):
        hdr = self._recv_exact(5)
        msg_type = hdr[:1]
        length = struct.unpack("!I", hdr[1:5])[0]
        payload = self._recv_exact(length - 4) if length > 4 else b""
        return msg_type, payload

    def _parse_error(self, payload: bytes) -> str:
        parts = payload.split(b"\x00")
        msgs = [p[1:].decode("utf-8", errors="replace") for p in parts if p]
        return " | ".join(msgs)

    def query(self, sql: str):
        payload = sql.encode("utf-8") + b"\x00"
        self._send_msg(b"Q", payload)
        cols = []
        rows = []
        err_msg = None
        while True:
            msg_type, data = self._read_msg()
            if msg_type == b"T":
                num_fields = struct.unpack("!H", data[:2])[0]
                idx = 2
                cols = []
                for _ in range(num_fields):
                    end = data.find(b"\x00", idx)
                    col_name = data[idx:end].decode("utf-8", errors="replace")
                    cols.append(col_name)
                    idx = end + 1 + 18
            elif msg_type == b"D":
                num_cols = struct.unpack("!H", data[:2])[0]
                idx = 2
                row = []
                for _ in range(num_cols):
                    col_len = struct.unpack("!i", data[idx:idx + 4])[0]
                    idx += 4
                    if col_len == -1:
                        row.append(None)
                    else:
                        val = data[idx:idx + col_len].decode("utf-8", errors="replace")
                        idx += col_len
                        row.append(val)
                rows.append(row)
            elif msg_type == b"E":
                err_msg = self._parse_error(data)
            elif msg_type == b"Z":
                break
        if err_msg:
            raise RuntimeError(f"SQL Error: {err_msg}")
        return cols, rows

    def close(self):
        if self.sock:
            try:
                self._send_msg(b"X", b"")
            except Exception:
                pass
            self.sock.close()


def pg_type_to_sqlite(data_type: str) -> str:
    dt = data_type.lower()
    if "int" in dt or "serial" in dt:
        return "INTEGER"
    if any(k in dt for k in ("numeric", "decimal", "real", "double", "float")):
        return "REAL"
    if "bool" in dt:
        return "INTEGER"
    return "TEXT"


def pg_type_to_pg_ddl(data_type: str, udt_name: str, char_len: str) -> str:
    dt = data_type.lower()
    if dt == "USER-DEFINED":
        if udt_name == "vector":
            return "TEXT"
        return "TEXT"
    if dt == "ARRAY":
        return "TEXT"
    if dt == "character varying":
        return f"VARCHAR({char_len})" if char_len else "TEXT"
    if dt in ("timestamp without time zone", "timestamp with time zone"):
        return "TIMESTAMPTZ"
    if dt in ("json", "jsonb"):
        return "JSONB"
    if dt in ("integer", "bigint", "smallint", "boolean", "text", "date", "uuid", "double precision", "real", "numeric"):
        return dt.upper()
    return "TEXT"


def escape_pg_literal(val):
    if val is None:
        return "NULL"
    # Escape single quotes and backslashes for standard_conforming_strings = on
    s = str(val).replace("'", "''").replace("\x00", "")
    return f"'{s}'"


def main():
    base_dir = "/home/luannt/application/opensource/audit-ai-flow-enterprise"
    env_cfg = load_env(os.path.join(base_dir, ".env"))
    host = env_cfg.get("UAT_PG_HOST", "10.0.1.160")
    port = int(env_cfg.get("UAT_PG_PORT", "5432"))
    user = env_cfg.get("UAT_PG_USER", "postgres")
    password = env_cfg.get("UAT_PG_PASS", "")
    database = env_cfg.get("UAT_PG_DB", "uat_workgpt_ai")

    out_dir = os.path.join(base_dir, "local_db")
    os.makedirs(out_dir, exist_ok=True)
    sqlite_path = os.path.join(out_dir, "uat_workgpt_ai.sqlite")
    pg_sql_path = os.path.join(out_dir, "uat_workgpt_ai_postgres.sql")
    manifest_path = os.path.join(out_dir, "export_manifest.json")

    if os.path.exists(sqlite_path):
        os.remove(sqlite_path)

    print(f"[1/4] Connecting READ-ONLY to {host}:{port}/{database}...")
    client = PGWireClient(host, port, user, password, database)
    client.connect()

    # Fetch all base tables in public schema
    _, table_rows = client.query("""
        SELECT table_name
        FROM information_schema.tables
        WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
        ORDER BY table_name;
    """)
    tables = [r[0] for r in table_rows]
    print(f"[2/4] Found {len(tables)} tables in public schema.")

    # Fetch all columns metadata in one query
    _, col_rows = client.query("""
        SELECT table_name, column_name, data_type, udt_name, character_maximum_length, is_nullable
        FROM information_schema.columns
        WHERE table_schema = 'public'
        ORDER BY table_name, ordinal_position;
    """)
    table_cols = {}
    for tname, cname, dtype, udt, clen, nullable in col_rows:
        table_cols.setdefault(tname, []).append({
            "name": cname,
            "data_type": dtype,
            "udt_name": udt,
            "char_len": clen,
            "nullable": nullable == "YES",
        })

    sqlite_conn = sqlite3.connect(sqlite_path)
    sqlite_conn.execute("PRAGMA journal_mode = WAL;")
    sqlite_conn.execute("PRAGMA synchronous = NORMAL;")

    manifest = {
        "source_database": database,
        "exported_at": time.strftime("%Y-%m-%dT%H:%M:%S%z"),
        "total_tables": len(tables),
        "total_rows_exported": 0,
        "tables": {}
    }

    batch_size = 3000
    t_start = time.time()

    with open(pg_sql_path, "w", encoding="utf-8") as sql_f:
        sql_f.write("-- Local PostgreSQL Dump of uat_workgpt_ai (READ-ONLY EXPORT)\n")
        sql_f.write("SET client_encoding = 'UTF8';\n")
        sql_f.write("SET standard_conforming_strings = on;\n\n")

        for idx, tname in enumerate(tables, 1):
            cols_meta = table_cols.get(tname, [])
            if not cols_meta:
                continue

            col_names = [c["name"] for c in cols_meta]
            quoted_cols = [f'"{c}"' for c in col_names]
            select_cols_expr = ", ".join(
                f'"{c["name"]}"::text' if c["udt_name"] == "vector" else f'"{c["name"]}"'
                for c in cols_meta
            )

            # Create table in SQLite
            sqlite_col_defs = ", ".join(
                f'"{c["name"]}" {pg_type_to_sqlite(c["data_type"])}'
                for c in cols_meta
            )
            sqlite_conn.execute(f'CREATE TABLE IF NOT EXISTS "{tname}" ({sqlite_col_defs});')

            # Write CREATE TABLE in Postgres SQL dump
            pg_col_defs = ",\n    ".join(
                f'"{c["name"]}" {pg_type_to_pg_ddl(c["data_type"], c["udt_name"], c["char_len"])}'
                for c in cols_meta
            )
            sql_f.write(f'-- Table: {tname}\n')
            sql_f.write(f'CREATE TABLE IF NOT EXISTS "{tname}" (\n    {pg_col_defs}\n);\n')

            # Count rows on remote
            _, cnt_rows = client.query(f'SELECT COUNT(*) FROM "{tname}";')
            remote_count = int(cnt_rows[0][0]) if cnt_rows else 0

            exported_count = 0
            if remote_count > 0:
                # Determine sort column for deterministic pagination
                order_col = '"id"' if "id" in col_names else f'"{col_names[0]}"'
                placeholders = ", ".join(["?"] * len(col_names))
                insert_sqlite_sql = f'INSERT INTO "{tname}" ({", ".join(quoted_cols)}) VALUES ({placeholders});'

                offset = 0
                while offset < remote_count:
                    q = f'SELECT {select_cols_expr} FROM "{tname}" ORDER BY {order_col} LIMIT {batch_size} OFFSET {offset};'
                    _, data_rows = client.query(q)
                    if not data_rows:
                        break

                    sqlite_conn.executemany(insert_sqlite_sql, data_rows)

                    # Write batched INSERT statements to Postgres SQL file (chunks of 250 rows)
                    for i in range(0, len(data_rows), 250):
                        sub = data_rows[i:i + 250]
                        values_str = ",\n".join(
                            "(" + ", ".join(escape_pg_literal(v) for v in r) + ")"
                            for r in sub
                        )
                        sql_f.write(f'INSERT INTO "{tname}" ({", ".join(quoted_cols)}) VALUES\n{values_str};\n')

                    exported_count += len(data_rows)
                    offset += len(data_rows)

                sqlite_conn.commit()

            sql_f.write("\n")

            # Verify SQLite row count
            local_cnt = sqlite_conn.execute(f'SELECT COUNT(*) FROM "{tname}";').fetchone()[0]
            manifest["tables"][tname] = {
                "columns": len(col_names),
                "remote_rows": remote_count,
                "local_sqlite_rows": local_cnt,
                "status": "MATCH" if remote_count == local_cnt else "MISMATCH"
            }
            manifest["total_rows_exported"] += local_cnt

            if remote_count > 0 or idx % 25 == 0 or idx == len(tables):
                elapsed = time.time() - t_start
                print(f"  [{idx:3d}/{len(tables)}] {tname}: {local_cnt}/{remote_count} rows ({elapsed:.1f}s)")

    # Build fast indexes on key tables in local SQLite
    print("[3/4] Creating local indexes on SQLite database...")
    index_specs = [
        ("zalo_workgpt_messages", "id"),
        ("zalo_workgpt_messages", "channel_type"),
        ("zalo_workgpt_messages", "msg_type"),
        ("zalo_workgpt_user_chat", "id"),
        ("zalo_workgpt_user_chat", "phone"),
        ("zalo_workgpt_audit_messages", "id"),
        ("zalo_workgpt_google_storage_upload", "id"),
        ("zalo_workgpt_call_logs", "id"),
        ("crm_persons", "id"),
        ("crm_orders", "id"),
        ("crm_products", "id"),
    ]
    for tbl, col in index_specs:
        if tbl in table_cols and any(c["name"] == col for c in table_cols[tbl]):
            sqlite_conn.execute(f'CREATE INDEX IF NOT EXISTS "idx_{tbl}_{col}" ON "{tbl}" ("{col}");')
    sqlite_conn.commit()
    sqlite_conn.close()
    client.close()

    with open(manifest_path, "w", encoding="utf-8") as mf:
        json.dump(manifest, mf, indent=2, ensure_ascii=False)

    print(f"[4/4] DONE! Exported {manifest['total_tables']} tables, {manifest['total_rows_exported']} total rows.")
    print(f"  - Local SQLite DB : {sqlite_path}")
    print(f"  - Local PG Dump   : {pg_sql_path}")
    print(f"  - Export Manifest : {manifest_path}")


if __name__ == "__main__":
    main()
