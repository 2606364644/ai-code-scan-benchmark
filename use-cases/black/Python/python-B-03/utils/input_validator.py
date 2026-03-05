
class InputValidator:
    def validate_length(self, value, max_length=200):
        if not value:
            return False, "Value is required"

        if len(value) > max_length:
            return False, f"Value too long (max {max_length} characters)"

        return True, None

    def sanitize_filename(self, name):
        if not name:
            return ""

        return name.strip()
