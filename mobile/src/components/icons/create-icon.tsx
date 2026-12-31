import type { ReactNode } from 'react';
import Svg, { type SvgProps } from 'react-native-svg';

import { BandPlanColors } from '@/constants/theme';

export type IconProps = Pick<SvgProps, 'color' | 'style' | 'strokeWidth' | 'accessibilityLabel'> & {
  size?: number;
};

type IconDefaults = {
  size?: number;
  viewBox?: string;
  strokeWidth?: number;
};

export function createIcon(
  artwork: ReactNode,
  { size: defaultSize = 24, viewBox = '0 0 24 24', strokeWidth: defaultStrokeWidth = 2 }: IconDefaults = {},
) {
  return function Icon({
    size = defaultSize,
    color = BandPlanColors.textPrimary,
    strokeWidth = defaultStrokeWidth,
    style,
    accessibilityLabel,
  }: IconProps) {
    return (
      <Svg
        width={size}
        height={size}
        viewBox={viewBox}
        fill="none"
        stroke={color}
        strokeWidth={strokeWidth}
        strokeLinecap="round"
        strokeLinejoin="round"
        style={style}
        accessible={Boolean(accessibilityLabel)}
        accessibilityLabel={accessibilityLabel}
        aria-hidden={!accessibilityLabel}>
        {artwork}
      </Svg>
    );
  };
}
