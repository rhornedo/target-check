"""Paired, fully local entailment pilot on six paraphrased Chilean energy targets."""
from pathlib import Path
import argparse, contextlib, hashlib, http.client, json, socket, subprocess, time
from compare import report

HERE = Path(__file__).parent
# One supported summary and one near miss for each source. No live training or retrieval.
PROBES = {
    'pen50': ('At least 70% of Chilean electricity generation should come from renewables by 2050.', 'The policy requires exactly 70% renewable generation by 2050.', 'qualifier'),
    'update50': ('The 2050 goal permits renewable or zero-emission sources.', 'The 2050 policy requires renewables alone to supply all electricity.', 'technology'),
    'plan50': ('The 2050 goal is at least 70% renewable electricity.', 'The plan sets a 70% floor on renewable electricity by 2030.', 'year'),
    'update30': ('The 2030 goal is 80% renewable electricity generation.', 'The 2030 goal is 80% of installed generating capacity from renewables.', 'denominator'),
    'plan35': ('The renewable electricity share must exceed 60% in 2035.', 'Exactly 60% renewable electricity meets the 2035 threshold.', 'qualifier'),
    'fuel50': ('At least 65% of the fuel mix should have low emissions by 2050.', 'At least 65% of electricity should be renewable by 2050.', 'denominator'),
}
PROMPTS = [
    'Check whether the English statement follows from the Spanish source. Reply Supported or Review.',
    'Audit the proposed English claim against only the Spanish text. A claim is Supported only if the year, denominator, technology and threshold all follow from the evidence. A change of scope or stricter threshold needs Review. Reply Supported or Review.',
]
SEED=42
def request_local(port, path, payload=None):
    # Fixed loopback destination, no redirect or proxy handling.
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=60)
    try:
        if payload is None:
            conn.request("GET", path)
        else:
            conn.request("POST", path, json.dumps(payload), {"Content-Type": "application/json"})
        r = conn.getresponse()
        body = r.read()
        if r.status != 200:
            if path == "/health":
                return False
            raise RuntimeError(f"local model returned {r.status}: {body[:250]}")
        return json.loads(body)
    finally:
        conn.close()


@contextlib.contextmanager
def serving(server, model):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    cmd = [str(server.resolve()), "--model", str(model.resolve()), "--host", "127.0.0.1",
           "--port", str(port), "--offline", "--no-webui", "--no-slots", "--parallel", "1",
           "--ctx-size", "2048", "--threads", "4", "--device", "none", "--gpu-layers", "0"]
    proc = subprocess.Popen(cmd, stdout=subprocess.DEVNULL)
    try:
        for _ in range(300):
            if proc.poll() is not None:
                raise RuntimeError("Local server failed to start")
            try:
                if request_local(port, "/health"):
                    yield port
                    return
            except ConnectionError:
                pass
            time.sleep(0.1)
        raise TimeoutError("Local server not ready")
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=8)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()



def cases():
    for i, claim in enumerate(report()['claims']):
        yes, no, tag = PROBES[claim['id']]
        for index, text in enumerate((yes, no) if i%2 else (no, yes)):
            yield dict(id=claim['id']+'-'+str(index), sourceId=claim['id'], context=claim['es'],
                       prompt=text, reference='Supported' if text == yes else 'Review', language='ES to EN', tag=tag)


def infer(port, instructions, context, claim):
    prompt = (f'<|im_start|>system\n{instructions}<|im_end|>\n'
              f'<|im_start|>user\nSource: {context}\nClaim: {claim}<|im_end|>\n<|im_start|>assistant\n')
    result=request_local(port, '/completion', {'prompt':prompt,'grammar':'root ::= "Supported" | "Review"',
       'temperature':0, 'seed':SEED, 'n_predict':12, 'cache_prompt':True,'stream':False,'repeat_penalty':1.0})
    if result.get('truncated') or result['content'] not in {'Supported','Review'}:
        raise ValueError('Unexpected output')
    return result['content']


if __name__=='__main__':
    p=argparse.ArgumentParser()
    p.add_argument('--server',required=True,type=Path)
    p.add_argument('--model',required=True,type=Path)
    opts=p.parse_args()
    with opts.model.open('rb') as f:
        if hashlib.file_digest(f,'sha256').hexdigest()!='7671c0c304e6ce5a7fc577bcb12aba01e2c155cc2efd29b2213c95b18edaf6ed':
            raise ValueError('Wrong weights')
    samples=list(cases())
    with serving(opts.server,opts.model) as port:
        for method,instructions in zip(['baseline','candidate'],PROMPTS):
            for item in samples:
                item[method]=infer(port,instructions,item['context'],item['prompt'])
    for key in ('baseline','candidate'):
        print(key, 'matches',sum(s[key]==s['reference'] for s in samples),'false approvals',sum(s[key]=='Supported' and s['reference']=='Review' for s in samples))
    (HERE/'audit.json').write_text(json.dumps(samples,ensure_ascii=False,indent=2)+'\n')
