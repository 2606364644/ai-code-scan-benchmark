"""
Security Checker - Provides partial defense mechanisms
"""
import re

class SecurityChecker:
    def __init__(self):
        # Blacklist of dangerous SQL keywords
        self.sql_blacklist = [
            'drop', 'delete', 'insert', 'update',
            'exec', 'execute', 'union', 'script'
        ]

    def is_safe_identifier(self, identifier):
        """
        Partial defense: Checks against blacklist
        WEAKNESS: Can be bypassed with case mixing, encoding, or other SQL syntax
        """
        if not identifier:
            return False

        # Convert to lowercase for checking
        lower_id = identifier.lower()

        # Check blacklist - but incomplete
        for keyword in self.sql_blacklist:
            if keyword in lower_id:
                return False

        # Check for comment sequences
        if '--' in identifier or '/*' in identifier or '*/' in identifier:
            return False

        # Allow alphanumeric and underscore - BUT this still allows SQL injection
        # via subqueries, functions, etc.
        if re.match(r'^[a-zA-Z0-9_\s,\(\)]+$', identifier):
            return True

        return False

    def sanitize_column_name(self, column_name):
        """
        Weak sanitization - just removes some characters
        """
        # Remove quotes and semicolons
        sanitized = column_name.replace("'", "").replace('"', '').replace(';', '')

        return sanitized
