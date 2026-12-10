import type { SVGProps } from 'react';

type IconName = 'plus' | 'arrow-right' | 'arrow-up-right' | 'edit' | 'trash';

interface IconProps extends SVGProps<SVGSVGElement> {
    name: IconName;
}

export function Icon({ name, ...props }: IconProps) {
    const paths = {
        plus: <path d="M12 5v14M5 12h14" />,
        'arrow-right': <path d="M5 12h14m-6-6 6 6-6 6" />,
        'arrow-up-right': <path d="M7 17 17 7M7 7h10v10" />,
        edit: (
            <>
                <path d="m14 5 5 5M5 19l4-1 11-11a2.1 2.1 0 0 0-3-3L6 15l-1 4Z" />
                <path d="M13 19h7" />
            </>
        ),
        trash: (
            <>
                <path d="M4 7h16M10 7V4h4v3M6 7l1 13h10l1-13M10 11v5m4-5v5" />
            </>
        ),
    };

    return (
        <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            focusable="false"
            {...props}
        >
            {paths[name]}
        </svg>
    );
}
