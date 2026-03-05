

import time
import logging as log

from app.infrastructure.db_pool import get_db_pool

class MarketStatsRepository(object):

    def __init__(self, config):

        self.stats_table = config.get('mysql_proxy', 'stats_table',
                                      fallback='proxy_market_stats')
        self.pool = get_db_pool(config)

    def record_route(self, biz_type, action, target_market, gray):
        stmt = (
            "INSERT INTO {table} "
            "(biz_type, action, target_market, gray_flag, created) "
            "VALUES (%s, %s, %s, %s, %s)"
        ).format(table=self.stats_table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (
                biz_type, action, target_market, int(gray), int(time.time()),
            ))
            conn.commit()
        except Exception as e:
            log.warning('record_route 写入统计失败: %s', e)
        finally:
            conn.close()

    def get_route_summary(self, biz_type, start_ts, end_ts):
        stmt = (
            "SELECT target_market, COUNT(*) AS cnt "
            "FROM {table} "
            "WHERE biz_type = %s AND created BETWEEN %s AND %s "
            "GROUP BY target_market"
        ).format(table=self.stats_table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (biz_type, start_ts, end_ts))
            rows = cursor.fetchall()
            return {r['target_market']: r['cnt'] for r in rows}
        finally:
            conn.close()

    def get_gray_ratio(self, biz_type, window_seconds=3600):
        end_ts = int(time.time())
        start_ts = end_ts - window_seconds

        summary = self.get_route_summary(biz_type, start_ts, end_ts)
        total = sum(summary.values())
        if total == 0:
            return 0.0
        us_count = summary.get('US', 0)
        return round(us_count / total * 100, 2)

    def get_recent_actions(self, biz_type, limit=50):
        stmt = (
            "SELECT biz_type, action, target_market, gray_flag, created "
            "FROM {table} "
            "WHERE biz_type = %s "
            "ORDER BY created DESC LIMIT %s"
        ).format(table=self.stats_table)

        conn = self.pool.get()
        cursor = conn.cursor()
        try:
            cursor.execute(stmt, (biz_type, limit))
            return cursor.fetchall()
        finally:
            conn.close()
