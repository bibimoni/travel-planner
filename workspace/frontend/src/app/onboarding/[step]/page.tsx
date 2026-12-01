import { OnboardingQuestion } from '@/modules/preferences/components/OnboardingQuestion';

export default async function OnboardingStepPage({
  params,
}: {
  params: Promise<{ step: string }>;
}) {
  const { step } = await params;
  return <OnboardingQuestion step={Number(step) || 1} />;
}
