"""gRPC server with the standard health service and a pod's own services."""

from __future__ import annotations

import logging
import os
import signal
from collections.abc import Callable
from concurrent import futures

import grpc
from grpc_health.v1 import health, health_pb2, health_pb2_grpc

from common.backend import load_backend

log = logging.getLogger("voicecrm.ml")
DEFAULT_PORT = 50051


def build_server(
    pod: str, address: str, register: Callable[[grpc.Server], None] | None = None
) -> tuple[grpc.Server, int]:
    backend = load_backend(pod)
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    servicer = health.HealthServicer()
    health_pb2_grpc.add_HealthServicer_to_server(servicer, server)
    if register:
        register(server)
    port = server.add_insecure_port(address)
    for name in ("", pod):
        servicer.set(name, health_pb2.HealthCheckResponse.SERVING)
    log.info("%s ready with %s backend", pod, backend.kind)
    return server, port


def run(pod: str, register: Callable[[grpc.Server], None] | None = None) -> None:
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    server, port = build_server(pod, f"[::]:{os.environ.get('PORT', DEFAULT_PORT)}", register)
    server.start()
    log.info("%s listening on :%d", pod, port)
    signal.signal(signal.SIGTERM, lambda *_: server.stop(grace=10))
    server.wait_for_termination()
