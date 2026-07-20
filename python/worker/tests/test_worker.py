from python_worker import build_response


def test_build_response_trims_outer_whitespace() -> None:
    response = build_response("  Pixi  ")
    assert response.message == "Pixi"


def test_build_response_allows_an_empty_message() -> None:
    response = build_response("   ")
    assert response.message == ""
