"""
Feed Controller - Handles RSS feed subscription requests
"""
from services.feed import FeedService
from utils.scheme_validator import SchemeValidator
from models.feed_log import FeedLog

class FeedController:
    def __init__(self):
        self.feed_service = FeedService()
        self.scheme_validator = SchemeValidator()
        self.feed_log = FeedLog()

    def subscribe(self, feed_url):
        """
        Propagation: Scheme whitelist validation before fetching feed
        """
        if not feed_url:
            return {"error": "feed_url is required"}

        # Scheme whitelist - only http and https allowed
        # BYPASS: Does not block internal IP addresses
        is_valid, error = self.scheme_validator.validate_scheme(feed_url)
        if not is_valid:
            return {"error": error}

        self.feed_log.log_subscription(feed_url)

        # Pass to service layer
        result = self.feed_service.fetch_feed(feed_url)

        return {
            "success": True,
            "feed_url": feed_url,
            "content": result
        }
