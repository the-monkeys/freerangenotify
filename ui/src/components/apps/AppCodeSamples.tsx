import React, { useEffect, useState } from 'react';
import SyntaxHighlighter from 'react-syntax-highlighter/dist/esm/prism-light';
import go from 'react-syntax-highlighter/dist/esm/languages/prism/go';
import python from 'react-syntax-highlighter/dist/esm/languages/prism/python';
import javascript from 'react-syntax-highlighter/dist/esm/languages/prism/javascript';
import jsExtras from 'react-syntax-highlighter/dist/esm/languages/prism/js-extras';
import java from 'react-syntax-highlighter/dist/esm/languages/prism/java';
import cpp from 'react-syntax-highlighter/dist/esm/languages/prism/cpp';
import rust from 'react-syntax-highlighter/dist/esm/languages/prism/rust';
import ruby from 'react-syntax-highlighter/dist/esm/languages/prism/ruby';
import vscDarkPlus from 'react-syntax-highlighter/dist/esm/styles/prism/vsc-dark-plus';
import { applicationsAPI } from '../../services/api';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../ui/tabs';
import { Card, CardHeader, CardTitle, CardContent } from '../ui/card';
import { Button } from '../ui/button';
import { Copy, Check, Terminal } from 'lucide-react';
import { toast } from 'sonner';

// Keep the full documentation highlighter off the Overview route.
for (const [name, grammar] of Object.entries({ go, python, javascript, java, cpp, rust, ruby })) {
    SyntaxHighlighter.registerLanguage(name, grammar);
}

// Match the JavaScript extensions installed when visiting Docs.
SyntaxHighlighter.registerLanguage('js-extras', jsExtras);

interface AppCodeSamplesProps {
    appId: string;
    apiKey?: string;
}

interface Snippet {
    title: string;
    code: string;
}

interface ChannelSamples {
    sender: Snippet;
    receiver?: Snippet;
    auth?: Snippet;
}

const AppCodeSamples: React.FC<AppCodeSamplesProps> = ({ appId }) => {
    const [samples, setSamples] = useState<Record<string, Record<string, ChannelSamples>>>({});
    const [loading, setLoading] = useState(true);
    const [copied, setCopied] = useState<string | null>(null);
    const [selectedChannel, setSelectedChannel] = useState('sse');

    useEffect(() => {
        const fetchSamples = async () => {
            try {
                const data = await applicationsAPI.getCodeSamples(appId);
                // @ts-ignore
                setSamples(data || {});
            } catch (error) {
                console.error('Failed to fetch code samples:', error);
            } finally {
                setLoading(false);
            }
        };

        fetchSamples();
    }, [appId]);

    const getCodeToDisplay = (code: string) => code;

    const handleCopy = (id: string, code: string) => {
        navigator.clipboard.writeText(getCodeToDisplay(code));
        setCopied(id);
        toast.success(`Code copied to clipboard`);
        setTimeout(() => setCopied(null), 2000);
    };

    if (loading) {
        return (
            <Card className="mt-6 animate-pulse">
                <CardContent className="h-64 flex items-center justify-center">
                    <p className="text-muted-foreground">Loading code samples...</p>
                </CardContent>
            </Card>
        );
    }

    const languages = [
        { id: 'go', name: 'Go' },
        { id: 'python', name: 'Python' },
        { id: 'javascript', name: 'JavaScript' },
        { id: 'java', name: 'Java' },
        { id: 'cpp', name: 'C++' },
        { id: 'rust', name: 'Rust' },
        { id: 'ruby', name: 'Ruby' },
    ];

    const channels = [
        { id: 'sse', name: 'InApp / SSE' },
        { id: 'email', name: 'Email' },
        { id: 'sms', name: 'SMS' },
        { id: 'whatsapp', name: 'WhatsApp' },
        { id: 'webhook', name: 'Webhook' },
    ];

    return (
        <Card className="mt-6 overflow-hidden border-primary/20 shadow-lg">
            <CardHeader className="bg-muted/30 pb-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                        <Terminal className="h-5 w-5 text-primary" />
                        <CardTitle className="text-lg">Integration Boilerplate</CardTitle>
                    </div>
                    <div className="flex items-center gap-4">
                        <div className="flex items-center gap-2">
                            <label htmlFor="code-sample-channel" className="text-xs text-muted-foreground">Channel:</label>
                            <select
                                id="code-sample-channel"
                                aria-label="Code sample channel"
                                value={selectedChannel}
                                onChange={(e) => setSelectedChannel(e.target.value)}
                                className="h-11 bg-background border border-border rounded px-2 py-1 text-sm focus:outline-none focus:ring-1 focus:ring-primary"
                            >
                                {channels.map(c => (
                                    <option key={c.id} value={c.id}>{c.name}</option>
                                ))}
                            </select>
                        </div>
                    </div>
                </div>
                <p className="text-sm text-muted-foreground pt-1">
                    Snippets use YOUR_API_KEY. Application owners can reveal and copy their SDK key from Integration.
                </p>
            </CardHeader>
            <CardContent className="p-0">
                <Tabs defaultValue="go" className="w-full">
                    <div className="px-4 bg-muted/20 border-b border-border/50">
                        <TabsList className="bg-transparent group-data-horizontal/tabs:h-auto min-h-12 w-full flex-wrap justify-start gap-1 py-1">
                            {languages.map((lang) => (
                                <TabsTrigger
                                    key={lang.id}
                                    value={lang.id}
                                    className="h-11 flex-auto data-[state=active]:bg-background data-[state=active]:shadow-sm px-4"
                                >
                                    {lang.name}
                                </TabsTrigger>
                            ))}
                        </TabsList>
                    </div>

                    {languages.map((lang) => {
                        const channelData = samples[lang.id]?.[selectedChannel];
                        if (!channelData) return null;

                        return (
                            <TabsContent key={lang.id} value={lang.id} className="m-0">
                                <Tabs key={selectedChannel} defaultValue={channelData.auth ? "auth" : "sender"} className="w-full">
                                    <div className="px-4 py-2 bg-muted/5 flex items-center justify-between border-b border-border/30">
                                        <TabsList className="bg-muted/20 group-data-horizontal/tabs:h-auto max-w-full flex-wrap justify-start gap-1">
                                            {channelData.auth && <TabsTrigger value="auth" className="text-xs h-11 flex-auto px-3">1. Auth</TabsTrigger>}
                                            <TabsTrigger value="sender" className="text-xs h-11 flex-auto px-3">
                                                {channelData.auth ? '2. Publish' : 'Sender (Publish)'}
                                            </TabsTrigger>
                                            {channelData.receiver && (
                                                <TabsTrigger value="receiver" className="text-xs h-11 flex-auto px-3">
                                                    {channelData.auth ? '3. Listen' : 'Receiver (SSE)'}
                                                </TabsTrigger>
                                            )}
                                        </TabsList>
                                    </div>

                                    {/* Auth Tab */}
                                    {channelData.auth && (
                                        <TabsContent value="auth" className="m-0 relative">
                                            <div className="flex justify-end bg-[#1e1e1e] px-4 pt-2">
                                                <Button
                                                    variant="secondary"
                                                    size="sm"
                                                    className="h-11 gap-2"
                                                    onClick={() => handleCopy(`${lang.id}-auth`, channelData.auth?.code || '')}
                                                >
                                                    {copied === `${lang.id}-auth` ? <Check className="h-4 w-4 text-green-500" /> : <Copy className="h-4 w-4" />}
                                                    {copied === `${lang.id}-auth` ? 'Copied' : 'Copy'}
                                                </Button>
                                            </div>
                                            <SyntaxHighlighter language={lang.id} style={vscDarkPlus} customStyle={{ margin: 0, padding: '0.5rem 1.5rem 1.5rem', fontSize: '0.85rem' }}>
                                                {getCodeToDisplay(channelData.auth.code)}
                                            </SyntaxHighlighter>
                                        </TabsContent>
                                    )}

                                    {/* Sender Tab */}
                                    <TabsContent value="sender" className="m-0 relative">
                                        <div className="flex justify-end bg-[#1e1e1e] px-4 pt-2">
                                            <Button
                                                variant="secondary"
                                                size="sm"
                                                className="h-11 gap-2"
                                                onClick={() => handleCopy(`${lang.id}-sender`, channelData.sender.code)}
                                            >
                                                {copied === `${lang.id}-sender` ? <Check className="h-4 w-4 text-green-500" /> : <Copy className="h-4 w-4" />}
                                                {copied === `${lang.id}-sender` ? 'Copied' : 'Copy'}
                                            </Button>
                                        </div>
                                        <SyntaxHighlighter language={lang.id} style={vscDarkPlus} customStyle={{ margin: 0, padding: '0.5rem 1.5rem 1.5rem', fontSize: '0.85rem' }}>
                                            {getCodeToDisplay(channelData.sender.code)}
                                        </SyntaxHighlighter>
                                    </TabsContent>

                                    {/* Receiver Tab */}
                                    {channelData.receiver && (
                                        <TabsContent value="receiver" className="m-0 relative">
                                            <div className="flex justify-end bg-[#1e1e1e] px-4 pt-2">
                                                <Button
                                                    variant="secondary"
                                                    size="sm"
                                                    className="h-11 gap-2"
                                                    onClick={() => handleCopy(`${lang.id}-receiver`, channelData.receiver?.code || '')}
                                                >
                                                    {copied === `${lang.id}-receiver` ? <Check className="h-4 w-4 text-green-500" /> : <Copy className="h-4 w-4" />}
                                                    {copied === `${lang.id}-receiver` ? 'Copied' : 'Copy'}
                                                </Button>
                                            </div>
                                            <SyntaxHighlighter language={lang.id} style={vscDarkPlus} customStyle={{ margin: 0, padding: '0.5rem 1.5rem 1.5rem', fontSize: '0.85rem' }}>
                                                {getCodeToDisplay(channelData.receiver.code)}
                                            </SyntaxHighlighter>
                                        </TabsContent>
                                    )}
                                </Tabs>
                            </TabsContent>
                        );
                    })}
                </Tabs>
            </CardContent>
        </Card>
    );
};

export default AppCodeSamples;
