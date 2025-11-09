from concurrent import futures
import asyncio
import os
import grpc
import proto_llo.llo_pb2 as llo_pb2
import proto_llo.llo_pb2_grpc as llo_grpc
from inference import run_inference

class AIWorkerServicer(llo_grpc.AIWorkerServicer):
    async def Infer(self, request, context):
        job_id = request.job_id
        prompt = request.prompt
        model = request.model
        result = await run_inference(prompt, model)
        return llo_pb2.InferResponse(job_id=job_id, result=result, ok=True)
    
    async def Health(self, request, context):
        return llo_pb2.HealthResponse(ok=True, msg='ok')
    
async def serve():
    server = grpc.aio.server()
    llo_grpc.add_AIWorkerServicer_to_server(AIWorkerServicer(), server)
    port = os.getenv('GRPC_PORT', '50051')
    server.add_insecure_port(f'[::]:{port}')
    await server.start()
    print('AI gRPC server started on', port)
    await server.wait_for_termination()

if __name__ == '__main__':
    asyncio.run(serve())