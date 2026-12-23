import { loadConfig } from "./config.js";
import { HarnessRunner, takeServiceToken } from "./runner.js";
import { materializeAgentDir } from "./models.js";

async function main() {
  const config = await loadConfig(process.env.HARNESS_CONFIG ?? "/config/harness/config.yaml");
  config.agentDir = await materializeAgentDir(config.agentDir, config);
  const runner = new HarnessRunner(config, takeServiceToken());
  let stopping = false;
  const stop = async () => {
    if (stopping) return;
    stopping = true;
    await runner.stop();
  };
  process.on("SIGINT", () => { void stop().then(() => process.exit(0)); });
  process.on("SIGTERM", () => { void stop().then(() => process.exit(0)); });
  await runner.start();
}

main().catch((error) => {
  console.error(`harness: ${error instanceof Error ? error.message : String(error)}`);
  process.exit(1);
});
