# Errors are RFC 9457 problems with a stable code

Every error response is `application/problem+json`, extended with a stable `code` and, for invalid requests, an `errors` list of fields. Agents consuming the API can branch on `code` and correct a request from `errors`, without interpreting free text. Changing a `code` breaks clients, so treat it as part of the contract.
