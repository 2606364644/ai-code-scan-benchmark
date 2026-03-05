

import logging as log
from flask import Flask

from app.controllers.market_controller import market_bp
from app.controllers.gray_controller import gray_bp
from app.middleware.auth import register_auth_middleware
from app.middleware.logging_middleware import register_logging_middleware

def create_app(config=None):
    app = Flask(__name__)

    if config is not None:
        app.config.update(config)

    _configure_logging(app)
    _register_blueprints(app)
    _register_middleware(app)

    log.info('Flask app created, blueprints registered')
    return app

def _configure_logging(app):
    if not app.debug:
        log.basicConfig(
            level=log.INFO,
            format='%(asctime)s %(levelname)s %(name)s %(message)s',
        )

def _register_blueprints(app):
    app.register_blueprint(market_bp, url_prefix='/api/v1/market')
    app.register_blueprint(gray_bp, url_prefix='/api/v1/gray')

def _register_middleware(app):
    register_auth_middleware(app)
    register_logging_middleware(app)
