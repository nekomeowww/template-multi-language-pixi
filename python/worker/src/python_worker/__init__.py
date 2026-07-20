from template.v1 import echo_pb2


def build_response(message: str) -> echo_pb2.EchoResponse:
    return echo_pb2.EchoResponse(message=message.strip())
