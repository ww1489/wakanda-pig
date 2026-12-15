package settings

import "wakanda-pig/internal/backend/wakanda"

// A service preset is an editable starting address, not a protocol group in
// the SDK catalog. Several regions and plans can share one model family.
type servicePreset struct {
	id, name, endpoint, api, aliases string
}

var servicePresets = []servicePreset{
	{"openai", "OpenAI", "api.openai.com/v1", wakanda.Responses, ""},
	{"anthropic", "Anthropic", "api.anthropic.com", wakanda.Anthropic, "claude"},
	{"google", "Google Gemini", "generativelanguage.googleapis.com/v1beta", wakanda.Google, ""},
	{"openrouter", "OpenRouter", "openrouter.ai/api/v1", wakanda.Completions, ""},
	{"groq", "Groq", "api.groq.com/openai/v1", wakanda.Completions, ""},
	{"xai", "xAI", "api.x.ai/v1", wakanda.Completions, "grok"},
	{"mistral", "Mistral", "api.mistral.ai/v1", wakanda.Completions, ""},
	{"togetherai", "Together AI", "api.together.xyz/v1", wakanda.Completions, ""},
	{"fireworks-ai", "Fireworks", "api.fireworks.ai/inference/v1", wakanda.Completions, ""},
	{"opencode-go", "OpenCode Go", "opencode.ai/zen/go/v1", wakanda.Completions, "opencode_go"},
	{"zai", "Z.AI", "api.z.ai/api/paas/v4", wakanda.Completions, "glm"},
	{"zai-coding-plan", "Z.AI Coding Plan", "api.z.ai/api/coding/paas/v4", wakanda.Completions, "glm"},
	{"deepseek", "DeepSeek", "api.deepseek.com", wakanda.Completions, ""},
	{"alibaba-cn", "通义千问", "dashscope.aliyuncs.com/compatible-mode/v1", wakanda.Completions, "Alibaba (China) qwen"},
	{"moonshotai-cn", "月之暗面", "api.moonshot.cn/v1", wakanda.Completions, "Moonshot AI (China) kimi"},
	{"zhipuai", "智谱 AI", "open.bigmodel.cn/api/paas/v4", wakanda.Completions, "Zhipu AI glm"},
	{"zhipuai-coding-plan", "智谱 AI Coding Plan", "open.bigmodel.cn/api/coding/paas/v4", wakanda.Completions, "Zhipu AI Coding Plan zai-coding-cn glm"},
	{"siliconflow-cn", "硅基流动", "api.siliconflow.cn/v1", wakanda.Completions, "SiliconFlow (China)"},
	{"volcengine", "火山方舟", "ark.cn-beijing.volces.com/api/v3", wakanda.Completions, "Volcengine Ark doubao 豆包"},
	{"minimax-cn", "MiniMax", "api.minimaxi.com/anthropic/v1", wakanda.Anthropic, ""},
	{"minimax-cn-openai", "MiniMax（OpenAI）", "api.minimaxi.com/v1", wakanda.Completions, "MiniMax (OpenAI) minimax-openai minimax-compatible"},
	{"stepfun-plan", "StepFun Plan（订阅）", "api.stepfun.com/step_plan/v1", wakanda.Anthropic, "stepfun-step-plan"},
	{"xiaomi", "小米", "api.xiaomimimo.com/v1", wakanda.Completions, "mimo"},
	{"kimi-for-coding", "Kimi 编程", "api.kimi.com/coding/v1", wakanda.Anthropic, "Kimi For Coding kimi-coding"},
	{"ant-ling", "Ant Ling", "api.ant-ling.com/v1", wakanda.Completions, ""},
	{"baseten", "Baseten", "inference.baseten.co/v1", wakanda.Completions, ""},
	{"cerebras", "Cerebras", "api.cerebras.ai/v1", wakanda.Completions, ""},
	{"huggingface", "Hugging Face", "router.huggingface.co/v1", wakanda.Completions, "hugging-face hf"},
	{"meta", "Meta", "api.meta.ai/v1", wakanda.Responses, ""},
	{"minimax", "MiniMax（国际）", "api.minimax.io/anthropic/v1", wakanda.Anthropic, "MiniMax (International)"},
	{"moonshotai", "Moonshot AI（国际）", "api.moonshot.ai/v1", wakanda.Completions, "Moonshot AI (International)"},
	{"nvidia", "NVIDIA", "integrate.api.nvidia.com/v1", wakanda.Completions, "nim"},
	{"opencode", "OpenCode Zen", "opencode.ai/zen/v1", wakanda.Completions, "opencode-zen"},
	{"vercel", "Vercel AI Gateway", "ai-gateway.vercel.sh/v1", wakanda.Completions, "vercel-ai-gateway"},
	{"alibaba-token-plan", "通义 Token 套餐", "token-plan.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1", wakanda.Completions, "Qwen Token Plan qwen-token-plan-individual"},
	{"alibaba-token-plan-cn", "通义 Token 套餐（中国）", "token-plan.cn-beijing.maas.aliyuncs.com/compatible-mode/v1", wakanda.Completions, "Qwen Token Plan (China) qwen-token-plan-cn qwen-token-plan-individual-cn"},
	{"xiaomi-token-plan-cn", "小米 Token 套餐（中国）", "token-plan-cn.xiaomimimo.com/v1", wakanda.Completions, "Xiaomi Token Plan (China)"},
	{"xiaomi-token-plan-ams", "小米 Token 套餐（欧洲）", "token-plan-ams.xiaomimimo.com/v1", wakanda.Completions, "Xiaomi Token Plan (Europe)"},
	{"xiaomi-token-plan-sgp", "小米 Token 套餐（新加坡）", "token-plan-sgp.xiaomimimo.com/v1", wakanda.Completions, "Xiaomi Token Plan (Singapore)"},
}
