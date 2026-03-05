

import time
import logging as log

from app.infrastructure.db_pool import get_db_pool
from app.models.gray_config import GrayRecord

class GrayRepository(object):

    def __init__(self, config):

        self.table = config.get('mysql_proxy', 'table')
        self.pool = get_db_pool(config)

    def insert_procedure_gray(self, user_id, biz_type, procedure_id, market,
                               creation_request_id, gray=0):

        stmt = (
            "INSERT INTO {table} "
            "(user_id, biz_type, procedure_id, market, gray_flag, created, creation_request_id) "
            "VALUES (%s, %s, %s, %s, %s, %s, %s) "
            "ON DUPLICATE KEY UPDATE gray_flag = 1"
        ).format(table=self.table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (
                user_id, biz_type, procedure_id, market,
                gray, int(time.time()), creation_request_id,
            ))
            conn.commit()
            log.info('insert_procedure_gray ok: user=%s biz=%s proc=%s',
                     user_id, biz_type, procedure_id)
        finally:
            conn.close()

    def count_procedure_gray(self, biz_type, procedure_id, market_us_flag):
        stmt = (
            "SELECT COUNT(*) AS cnt FROM {table} "
            "WHERE biz_type = %s AND procedure_id = %s AND (market = %s OR gray_flag > 0)"
        ).format(table=self.table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (biz_type, procedure_id, market_us_flag))
            row = cursor.fetchone()
            return (row['cnt'] if row else 0) > 0
        finally:
            conn.close()

    def count_procedure_gray_by_request_id(self, biz_type, creation_request_id, market_us_flag):
        stmt = (
            "SELECT COUNT(*) AS cnt FROM {table} "
            "WHERE biz_type = %s AND creation_request_id = %s AND (market = %s OR gray_flag > 0)"
        ).format(table=self.table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (biz_type, creation_request_id, market_us_flag))
            row = cursor.fetchone()
            return (row['cnt'] if row else 0) > 0
        finally:
            conn.close()

    def list_gray_records(self, biz_type, limit=100):
        stmt = (
            "SELECT user_id, biz_type, procedure_id, market, gray_flag, created, creation_request_id "
            "FROM {table} WHERE biz_type = %s ORDER BY created DESC LIMIT %s"
        ).format(table=self.table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (biz_type, limit))
            rows = cursor.fetchall()
            return [GrayRecord(**r) for r in rows]
        finally:
            conn.close()
