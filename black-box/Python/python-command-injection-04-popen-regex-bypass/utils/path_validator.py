"""
Path Validator - Incomplete regex validation for path inputs
WEAKNESS: re.match without $ anchor allows bypass via newline injection
"""
import re

class PathValidator:
    def validate_path(self, path):
        """
        Validate path using regex whitelist
        VULNERABILITY: re.match only checks from the start of string,
        without $ anchor the pattern does not require matching to the end.
        Attacker can append newline + malicious command after a valid prefix.
        """
        if not path:
            return False, "Path is required"

        # VULNERABILITY: Missing $ anchor at end of pattern
        # re.match(r'^[a-zA-Z0-9_./ -]+', path) only checks prefix
        # '/safe/path\nwhoami' will match because '/safe/path' matches the pattern
        if not re.match(r'^[a-zA-Z0-9_./ -]+', path):
            return False, "Path contains invalid characters"

        return True, None

    def normalize_path(self, path):
        """Normalize path by stripping whitespace"""
        if not path:
            return ""
        return path.strip()
