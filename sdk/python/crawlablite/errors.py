class SDKError(Exception):
    """Base error for the Crawlablite SDK."""


class ConfigurationError(SDKError):
    """Missing or invalid task runtime configuration."""


class InvalidItemError(SDKError, ValueError):
    """An item cannot be safely encoded for the result sink."""


class MountError(SDKError):
    """A platform mount cannot be safely resolved. Never use a local fallback."""


class MountNotFoundError(MountError):
    """No mapping on the current execution host."""


class MountUnavailableError(MountError):
    """The controller, catalogue or actual container mount is unavailable."""


class MountReadOnlyError(MountError):
    """Writing was requested for a read-only mount."""


class AmbiguousMountError(MountError):
    """Several mappings match the source; use an explicit unique key."""


class SaveError(SDKError):
    """Current batch failed; it may already have been written. Never blindly retry."""

    def __init__(self, message, *, confirmed_count=0):
        super().__init__(message)
        self.confirmed_count = confirmed_count
