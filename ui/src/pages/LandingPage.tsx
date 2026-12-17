import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { motion } from 'motion/react';
import { ArrowUpRight } from 'lucide-react';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../components/ui/card';
import Header from '../components/Header';
import Footer from '../components/Footer';
import HeroIllustration from './HeroIllustration';
import PricingSection from '../components/PricingSection';

const HERO_TYPED_PHRASES = [
    'Delivery Headaches',
    'Channel Complexity',
    'Retry Chaos',
    'Provider Lock-in'
];

// Keep the typing clock local so it cannot redraw the header or the rest of the page.
const HeroPhrase = () => {
    const [preference] = useState(() => typeof window === 'undefined'
        ? undefined
        : window.matchMedia?.('(prefers-reduced-motion: reduce)'));
    const [reduced, setReduced] = useState(preference?.matches ?? false);
    const [index, setIndex] = useState(0);
    const [length, setLength] = useState(0);
    const [deleting, setDeleting] = useState(false);
    const phrase = HERO_TYPED_PHRASES[index];

    useEffect(() => {
        if (!preference) return;
        const update = () => setReduced(preference.matches);
        preference.addEventListener('change', update);
        return () => preference.removeEventListener('change', update);
    }, [preference]);

    useEffect(() => {
        if (reduced) return;
        const pause = !deleting && length === phrase.length;
        const timer = setTimeout(() => {
            if (pause) {
                setDeleting(true);
            } else if (deleting && length === 1) {
                setLength(0);
                setDeleting(false);
                setIndex(i => (i + 1) % HERO_TYPED_PHRASES.length);
            } else {
                setLength(length + (deleting ? -1 : 1));
            }
        }, pause ? 1300 : deleting ? 45 : 85);
        return () => clearTimeout(timer);
    }, [reduced, deleting, length, phrase]);

    return (
        <span className="inline-grid max-w-full align-top text-accent/80 dark:text-accent">
            <span className="sr-only">{HERO_TYPED_PHRASES[0]}</span>
            {/* Reserve the tallest wrapped phrase at this width, including caret space. */}
            {HERO_TYPED_PHRASES.map(text => (
                <span key={text} aria-hidden="true" className="invisible col-start-1 row-start-1 pr-1.5">{text}</span>
            ))}
            <span aria-hidden="true" className="col-start-1 row-start-1 pr-1.5">
                {reduced ? HERO_TYPED_PHRASES[0] : phrase.slice(0, length)}
                {!reduced && <span className="absolute ml-1 inline-block h-[0.95em] w-[1.5px] bg-accent animate-pulse" />}
            </span>
        </span>
    );
};

const LandingPage: React.FC = () => {
    const navigate = useNavigate();
    const { isAuthenticated } = useAuth();
    const [userCount, setUserCount] = useState<number | null>(null);

    const handleGetStarted = () => {
        if (isAuthenticated) {
            navigate('/apps');
        } else {
            navigate('/register');
        }
    };

    const showcaseProducts = [
        {
            name: 'Monkeys',
            type: 'Content Platform',
            description: 'A quality blogging community for technology, business, and science.',
            url: 'https://monkeys.com.co'
        },
        {
            name: 'Monkeys Identity',
            type: 'Identity and Access',
            description: 'A comprehensive identity management solution for secure authentication and user management.',
            url: 'https://identity.monkeys.support'
        }
    ];

    const capabilities = [
        {
            title: 'Scalable Processing',
            description: 'Queue-first architecture built for high throughput and predictable delivery latency.'
        },
        {
            title: 'Security by Default',
            description: 'API key controls, credential masking, and authenticated delivery pathways out of the box.'
        },
        {
            title: 'Real-time Visibility',
            description: 'Unified event tracking across email, push, SMS, webhook, and browser channels.'
        }
    ];

    useEffect(() => {
        // Fetch public stats without requiring auth; ignore failures.
        fetch('/v1/public/stats')
            .then((res) => res.ok ? res.json() : null)
            .then((data) => {
                if (data && typeof data.user_count === 'number') {
                    setUserCount(data.user_count);
                }
            })
            .catch(() => { /* ignore */ });
    }, []);

    return (
        <div className="bg-[radial-gradient(circle_at_top_left,rgba(var(--brand-orange-rgb),0.08),transparent_45%),radial-gradient(circle_at_bottom_right,rgba(18,18,18,0.08),transparent_40%)] text-foreground">
            <Header />
            <main>
                {/* Hero Section */}
                <section className="relative overflow-hidden border-b border-border/60">
                    <div className="absolute inset-0" />
                    <div className="relative max-w-7xl mx-auto px-4 sm:px-8 py-16 sm:py-24 md:py-28">
                        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-8 items-center">
                            <motion.div
                                initial={{ opacity: 0, x: -24 }}
                                animate={{ opacity: 1, x: 0 }}
                                transition={{ duration: 0.55, ease: 'easeOut' }}
                                className="min-w-0 max-w-3xl lg:col-span-7"
                            >
                                <Badge variant="outline" className="mb-6 border-border/80 bg-background/80">
                                    Notification Infra for Production Systems
                                </Badge>
                                <h1 className="text-4xl sm:text-5xl md:text-6xl font-semibold tracking-tight leading-[1.05] mb-6">
                                    Ship Notifications
                                    <br />
                                    Without{' '}
                                    <HeroPhrase />
                                </h1>
                                <p className="text-base sm:text-lg text-muted-foreground max-w-2xl leading-relaxed mb-10">
                                    FreeRange Notify gives your product one fast API for email, push, SMS, webhook, and real-time browser delivery,
                                    backed by queue-driven reliability and observability.
                                </p>
                                <div className="flex flex-col sm:flex-row items-start sm:items-center gap-3 sm:gap-4">
                                    <Button size="lg" className="min-h-11 px-7" onClick={handleGetStarted}>
                                        {isAuthenticated ? 'Go to Dashboard' : 'Start Building'}
                                    </Button>
                                    <Button
                                        size="lg"
                                        variant="outline"
                                        className="min-h-11 px-7"
                                        onClick={() => {
                                            const el = document.getElementById('pricing');
                                            if (el) {
                                                el.scrollIntoView({ behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' });
                                            } else {
                                                navigate('/pricing');
                                            }
                                        }}
                                    >
                                        View Pricing
                                    </Button>
                                </div>
                            </motion.div>

                            <div className="lg:col-span-5">
                                <HeroIllustration />
                            </div>
                        </div>

                        <motion.div
                            initial={{ opacity: 0, x: -20 }}
                            animate={{ opacity: 1, x: 0 }}
                            transition={{ duration: 0.5, delay: 0.12, ease: 'easeOut' }}
                            className="grid grid-cols-1 sm:grid-cols-4 gap-3 mt-12 sm:mt-14"
                        >
                            <Card className="border-border/70 bg-card/95 py-5">
                                <CardContent className="space-y-1">
                                    <p className="text-2xl font-semibold">5+</p>
                                    <p className="text-sm text-muted-foreground">Delivery channels</p>
                                </CardContent>
                            </Card>
                            <Card className="border-border/70 bg-card/95 py-5">
                                <CardContent className="space-y-1">
                                    <p className="text-2xl font-semibold">Queue-first</p>
                                    <p className="text-sm text-muted-foreground">Worker-based reliability</p>
                                </CardContent>
                            </Card>
                            <Card className="border-border/70 bg-card/95 py-5">
                                <CardContent className="space-y-1">
                                    <p className="text-2xl font-semibold">Real-time</p>
                                    <p className="text-sm text-muted-foreground">Live stream + analytics</p>
                                </CardContent>
                            </Card>
                            <Card className="border-border/70 bg-card/95 py-5">
                                <CardContent className="space-y-1">
                                    <p className="text-2xl font-semibold">
                                        {userCount !== null ? userCount.toLocaleString('en-IN') : '—'}
                                    </p>
                                    <p className="text-sm text-muted-foreground">Organizations + Accounts</p>
                                </CardContent>
                            </Card>
                        </motion.div>
                    </div>
                </section>

                {/* Capabilities Section */}
                <motion.section
                    initial={{ opacity: 0, x: -20 }}
                    whileInView={{ opacity: 1, x: 0 }}
                    viewport={{ once: true }}
                    transition={{ duration: 0.45, ease: 'easeOut' }}
                    className="py-14 sm:py-20"
                >
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="max-w-2xl mb-10">
                            <Badge variant="outline" className="mb-4 border-border/80 bg-background/80">Core Capabilities</Badge>
                            <h2 className="text-3xl sm:text-4xl tracking-tight mb-4">Built for modern product teams</h2>
                            <p className="text-muted-foreground text-base sm:text-lg">
                                Keep your app logic simple while FreeRange Notify handles routing, retries, provider abstractions, and delivery states.
                            </p>
                        </div>
                        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 sm:gap-6">
                            {capabilities.map((capability) => (
                                <Card key={capability.title} className="h-full border-border/70 bg-card transition-transform duration-200 hover:-translate-y-0.5">
                                    <CardHeader className="pb-3">
                                        <CardTitle className="text-lg">{capability.title}</CardTitle>
                                    </CardHeader>
                                    <CardContent>
                                        <CardDescription className="text-sm leading-relaxed text-muted-foreground">
                                            {capability.description}
                                        </CardDescription>
                                    </CardContent>
                                </Card>
                            ))}
                        </div>
                    </div>
                </motion.section>

                {/* Pricing Section */}
                <PricingSection
                    id="pricing"
                    heading="Transparent monthly plans with PAYG overage"
                    description={"Shared credit wallet pricing and 12-month credit validity."}
                    sectionClassName="py-14 sm:py-20 bg-linear-to-b from-background via-card/30 to-background border-y border-border/60"
                    footerNote="GST shown at 18% for India. Outside India, local taxes may differ."
                />

                {/* Showcase Section */}
                <motion.section
                    initial={{ opacity: 0, x: -20 }}
                    whileInView={{ opacity: 1, x: 0 }}
                    viewport={{ once: true }}
                    transition={{ duration: 0.45, ease: 'easeOut' }}
                    className="relative overflow-hidden py-14 sm:py-20 border-y border-border/60"
                >
                    <div className="pointer-events-none absolute inset-0 bg-[linear-gradient(to_bottom,transparent,rgba(18,18,18,0.03),transparent)]" />
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="relative z-10 mb-10 sm:mb-12 flex flex-col md:flex-row md:items-end md:justify-between gap-6">
                            <div>
                                <Badge variant="outline" className="mb-4 border-border/80 bg-background/80">Integrated Apps</Badge>
                                <h2 className="text-3xl sm:text-4xl tracking-tight mb-3">Built into real user journeys</h2>
                                <p className="text-muted-foreground text-base sm:text-lg max-w-2xl leading-relaxed">
                                    Production products rely on FreeRange Notify for critical updates, account events, and engagement flows.
                                </p>
                            </div>
                            <Button variant="outline" className="min-h-11 w-fit" onClick={() => navigate('/docs')}>
                                Integration Docs
                            </Button>
                        </div>

                        <div className="relative z-10 grid grid-cols-1 md:grid-cols-2 gap-4 sm:gap-6">
                            {showcaseProducts.map((product, index) => (
                                <motion.div
                                    key={product.name}
                                    initial={{ opacity: 0, x: -16 }}
                                    whileInView={{ opacity: 1, x: 0 }}
                                    viewport={{ once: true }}
                                    transition={{ duration: 0.35, delay: index * 0.08, ease: 'easeOut' }}
                                >
                                    <Card className="group h-full border-border/70 bg-background/90 backdrop-blur-sm transition-all duration-200 hover:-translate-y-0.5 hover:border-foreground/30 hover:shadow-sm">
                                        <CardHeader>
                                            <Badge variant="outline" className="w-fit text-[11px] text-muted-foreground border-border/70">
                                                {product.type}
                                            </Badge>
                                            <CardTitle className="text-xl">{product.name}</CardTitle>
                                            <CardDescription className="text-sm leading-relaxed text-muted-foreground">
                                                {product.description}
                                            </CardDescription>
                                        </CardHeader>
                                        <CardContent>
                                            <Button asChild variant="outline" className="min-h-11 w-fit gap-1.5">
                                                <a href={product.url} target="_blank" rel="noopener noreferrer">
                                                    Visit Product
                                                    <ArrowUpRight className="h-3.5 w-3.5" />
                                                </a>
                                            </Button>
                                        </CardContent>
                                    </Card>
                                </motion.div>
                            ))}
                        </div>
                    </div>
                </motion.section>
            </main>
            <Footer />
        </div>
    );
};

export default LandingPage;
