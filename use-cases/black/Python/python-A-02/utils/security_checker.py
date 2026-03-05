import re

class SecurityChecker:
    def __init__(self):

        self.sql_blacklist = [
            'drop', 'delete', 'insert', 'update',
            'exec', 'execute', 'union', 'script'
        ]

    def is_safe_identifier(self, identifier):
        if not identifier:
            return False

        lower_id = identifier.lower()

        for keyword in self.sql_blacklist:
            if keyword in lower_id:
                return False

        if '--' in identifier or '/*' in identifier or '*/' in identifier:
            return False

        if re.match(r'^[a-zA-Z0-9_\s,\(\)]+$', identifier):
            return True

        return False

    def sanitize_column_name(self, column_name):

        sanitized = column_name.replace("'", "").replace('"', '').replace(';', '')

        return sanitized
