import asyncio

async def run_inference(prompt: str, model: str | None = None) -> str:
    # placeholder: emulate some work and return reversed prompt
    await asyncio.sleep(1)
    return f"[model={model or 'defeault'}] {prompt[::-1]}"