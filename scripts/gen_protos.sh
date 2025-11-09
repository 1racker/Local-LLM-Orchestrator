set -e

PROTO_DIR=proto
OUT_GO=core/proto
OUT_PY=ai-python/proto

mkdir -p ${OUT_GO}
mkdir -p ${OUT_PY}

protoc --proto_path=${PROTO_DIR} \
    --go_out=${OUT_GO} --go_opt=paths=source_relative \
    --go-grpc_out=${OUT_GO} --go-grpc_opt=paths=source_relative \
    ${PROTO_DIR}/*.proto

python -m grpc_tools.protoc -I${PROTO_DIR} --python_out=${OUT_PY} --grpc_python_out=${OUT_PY} ${PROTO_DIR}/*proto
echo "Generated Go stubs -> ${OUT_GO}, Python stubs -> {OUT_PY}"