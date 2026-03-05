
class InputFormatter:
    def format_number(self, value):
        
        try:
            return int(value)
        except (ValueError, TypeError):
            return 4

    def remove_newlines(self, text):
        if not text:
            return ""

        cleaned = text.replace('\n', '').replace('\r', '')

        return cleaned

    def trim_whitespace(self, text):
        
        if not text:
            return ""

        return text.strip()
