export async function sleep(seconds: number): Promise<void> {
  return new Promise((res) => {
    setTimeout(res, seconds);
  });
}
